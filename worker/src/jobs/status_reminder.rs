//! 状态提醒：获取多日未更新的任务，按用户分组发送邮件提醒

use serde::Deserialize;

#[derive(Debug, Deserialize)]
struct TaskItem {
    id: u64,
    title: Option<String>,
    #[serde(rename = "user_id")]
    user_id: u64,
}

#[derive(Debug, Deserialize)]
struct UserTasksGroup {
    #[serde(rename = "user_id")]
    user_id: u64,
    email: Option<String>,
    #[serde(rename = "real_name")]
    real_name: Option<String>,
    tasks: Vec<TaskItem>,
}

#[derive(Debug, Deserialize)]
struct StaleApiResponse {
    data: Option<Vec<UserTasksGroup>>,
}

#[derive(Debug, Deserialize)]
struct SmtpConfig {
    #[serde(rename = "smtp_host")]
    host: Option<String>,
    #[serde(rename = "smtp_port")]
    port: Option<String>,
    #[serde(rename = "smtp_user")]
    user: Option<String>,
    #[serde(rename = "smtp_password")]
    password: Option<String>,
    #[serde(rename = "smtp_from")]
    from: Option<String>,
}

#[derive(Debug, Deserialize)]
struct SmtpApiResponse {
    data: Option<SmtpConfig>,
}

fn send_email_sync(
    host: &str,
    port: u16,
    user: &str,
    password: &str,
    from: &str,
    to: &str,
    subject: &str,
    body: &str,
) -> Result<(), Box<dyn std::error::Error + Send + Sync>> {
    use lettre::message::header::ContentType;
    use lettre::transport::smtp::authentication::Credentials;
    use lettre::{Message, SmtpTransport, Transport};

    let from_addr = format!("PlanFlow <{}>", from)
        .parse()
        .map_err(|e| format!("发件地址格式错误: {}", e))?;
    let to_addr = to.parse().map_err(|e| format!("收件地址格式错误: {}", e))?;

    let email = Message::builder()
        .from(from_addr)
        .to(to_addr)
        .subject(subject)
        .header(ContentType::TEXT_PLAIN)
        .body(body.to_string())?;

    let creds = Credentials::new(user.to_owned(), password.to_owned());
    let mailer = if port == 465 {
        SmtpTransport::relay(host)?
            .port(465)
            .credentials(creds)
            .build()
    } else {
        SmtpTransport::relay(host)?
            .port(port)
            .credentials(creds)
            .build()
    };

    mailer.send(&email)?;
    Ok(())
}

pub async fn execute(
    client: &reqwest::Client,
    base_url: &str,
    worker_key: &str,
    _date: &str,
) -> Result<String, Box<dyn std::error::Error + Send + Sync>> {
    let days = 3;

    // 1. 获取多日未更新的任务（按用户分组）
    let stale_url = format!("{}/internal/tasks/stale?days={}", base_url, days);
    let resp = client
        .get(&stale_url)
        .header("X-Worker-Key", worker_key)
        .send()
        .await?;

    if !resp.status().is_success() {
        return Err(format!("获取 stale 任务失败: {}", resp.status()).into());
    }

    let api: StaleApiResponse = resp.json().await?;
    let groups = api.data.unwrap_or_default();

    let total_tasks: usize = groups.iter().map(|g| g.tasks.len()).sum();
    if total_tasks == 0 {
        tracing::info!("无多日未更新任务");
        return Ok("无多日未更新任务".to_string());
    }

    // 2. 获取 SMTP 配置
    let smtp_url = format!("{}/internal/config/smtp", base_url);
    let smtp_resp = client
        .get(&smtp_url)
        .header("X-Worker-Key", worker_key)
        .send()
        .await?;

    if !smtp_resp.status().is_success() {
        return Err(format!("获取 SMTP 配置失败: {}", smtp_resp.status()).into());
    }

    let smtp_api: SmtpApiResponse = smtp_resp.json().await?;
    let smtp = match smtp_api.data {
        Some(c) => c,
        None => return Err("SMTP 配置为空".into()),
    };

    let host = smtp.host.as_deref().unwrap_or("").trim();
    if host.is_empty() {
        tracing::warn!("SMTP 未配置，跳过邮件发送");
        return Ok(format!("共 {} 个未更新任务，SMTP 未配置", total_tasks));
    }

    let port: u16 = smtp
        .port
        .as_deref()
        .unwrap_or("587")
        .trim()
        .parse()
        .unwrap_or(587);
    let user = smtp.user.as_deref().unwrap_or("").to_string();
    let password = smtp.password.as_deref().unwrap_or("").to_string();
    let from = smtp.from.as_deref().unwrap_or(user.as_str()).to_string();

    // 3. 按用户发邮件
    let mut sent = 0;
    let mut skipped = 0;

    for group in groups {
        let email = group.email.as_deref().unwrap_or("").trim();
        if email.is_empty() {
            skipped += 1;
            continue;
        }

        let name = group
            .real_name
            .as_deref()
            .filter(|s| !s.is_empty())
            .unwrap_or("用户");
        let subject = format!("【PlanFlow】您有 {} 个任务多日未更新", group.tasks.len());
        let mut body = format!(
            "您好 {}，\n\n以下任务已超过 {} 天未更新且未完成，请及时处理：\n\n",
            name, days
        );
        for (i, t) in group.tasks.iter().enumerate() {
            let title = t.title.as_deref().unwrap_or("(无标题)");
            body.push_str(&format!("{}. {}\n", i + 1, title));
        }
        body.push_str("\n请登录 PlanFlow 工作台更新任务状态。\n");

        let host = host.to_string();
        let user_c = user.clone();
        let password_c = password.clone();
        let from_c = from.clone();
        let to = email.to_string();
        let subject_c = subject.clone();
        let body_c = body.clone();

        match tokio::task::spawn_blocking(move || {
            send_email_sync(
                &host,
                port,
                &user_c,
                &password_c,
                &from_c,
                &to,
                &subject_c,
                &body_c,
            )
        })
        .await
        {
            Ok(Ok(())) => {
                tracing::info!("已向 {} 发送状态提醒邮件", email);
                sent += 1;
            }
            Ok(Err(e)) => tracing::error!("发送邮件到 {} 失败: {}", email, e),
            Err(e) => tracing::error!("spawn_blocking 异常: {}", e),
        }
    }

    Ok(format!(
        "共 {} 个未更新任务，已发 {} 封邮件，{} 个用户无邮箱",
        total_tasks, sent, skipped
    ))
}
