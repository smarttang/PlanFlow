//! 日报生成：拉取当日完成任务 + 模板，生成日报内容，写入 daily_reports 表

use serde::Deserialize;
use std::collections::HashMap;

#[derive(Debug, Deserialize, Clone)]
struct CompletedItem {
    id: u64,
    #[serde(rename = "user_id")]
    user_id: u64,
    title: Option<String>,
    #[serde(rename = "project_name")]
    project_name: Option<String>,
    hours: Option<f64>,
}

#[derive(Debug, Deserialize)]
struct TemplateItem {
    id: u64,
    name: Option<String>,
    #[serde(rename = "content_template")]
    content_template: Option<String>,
}

#[derive(Debug, Deserialize)]
struct ApiListResponse<T> {
    data: Option<Vec<T>>,
}

/// 替换模板占位符
fn render_template(tpl: &str, date: &str, tasks_text: &str, total_count: usize, total_hours: f64) -> String {
    let mut s = tpl.replace("{{date}}", date);
    s = s.replace("{{tasks}}", tasks_text);
    s = s.replace("{{total_count}}", &total_count.to_string());
    s = s.replace("{{total_hours}}", &format!("{:.1}", total_hours));
    s
}

/// 将任务列表格式化为文本行
fn format_tasks(items: &[CompletedItem]) -> String {
    items
        .iter()
        .map(|t| {
            let title = t.title.as_deref().unwrap_or("(无标题)");
            let project = t.project_name.as_deref().unwrap_or("-");
            let hours = t.hours.unwrap_or(1.0);
            format!("- {} [{}] ({:.1}h)", title, project, hours)
        })
        .collect::<Vec<_>>()
        .join("\n")
}

pub async fn execute(
    client: &reqwest::Client,
    base_url: &str,
    worker_key: &str,
    date: &str,
) -> Result<String, Box<dyn std::error::Error + Send + Sync>> {
    // 1. 拉取当日完成任务
    let url = format!("{}/internal/completed?date={}", base_url, date);
    let resp = client
        .get(&url)
        .header("X-Worker-Key", worker_key)
        .send()
        .await?;

    if !resp.status().is_success() {
        return Err(format!("获取完成任务失败: {}", resp.status()).into());
    }

    let api: ApiListResponse<CompletedItem> = resp.json().await?;
    let completed_list = api.data.unwrap_or_default();

    // 2. 拉取模板
    let tpl_url = format!("{}/internal/daily-report-templates", base_url);
    let tpl_resp = client
        .get(&tpl_url)
        .header("X-Worker-Key", worker_key)
        .send()
        .await?;

    if !tpl_resp.status().is_success() {
        return Err(format!("获取模板失败: {}", tpl_resp.status()).into());
    }

    let tpl_api: ApiListResponse<TemplateItem> = tpl_resp.json().await?;
    let templates = tpl_api.data.unwrap_or_default();
    let default_tpl = templates
        .first()
        .and_then(|t| t.content_template.as_deref())
        .unwrap_or("【日报】{{date}}\n今日完成 {{total_count}} 项任务。\n\n{{tasks}}");

    // 3. 按 user_id 分组
    let mut by_user: HashMap<u64, Vec<CompletedItem>> = HashMap::new();
    for item in &completed_list {
        by_user
            .entry(item.user_id)
            .or_default()
            .push(item.clone());
    }

    // 4. 为每个用户生成日报并 POST 写入
    let post_url = format!("{}/internal/daily-reports", base_url);
    let mut created = 0usize;

    for (user_id, tasks) in by_user.iter() {
        let total_hours: f64 = tasks.iter().map(|t| t.hours.unwrap_or(1.0)).sum();
        let tasks_text = format_tasks(tasks);
        let content = render_template(
            default_tpl,
            date,
            &tasks_text,
            tasks.len(),
            total_hours,
        );

        let body = serde_json::json!({
            "user_id": user_id,
            "report_date": date,
            "content": content
        });

        let post_resp = client
            .post(&post_url)
            .header("X-Worker-Key", worker_key)
            .header("Content-Type", "application/json")
            .json(&body)
            .send()
            .await?;

        if post_resp.status().is_success() {
            created += 1;
            tracing::info!("用户 {} 日报已写入", user_id);
        } else {
            tracing::warn!(
                "用户 {} 日报写入失败: {}",
                user_id,
                post_resp.status()
            );
        }
    }

    Ok(format!(
        "日报生成完成：{} 个用户，共 {} 项任务",
        created,
        completed_list.len()
    ))
}
