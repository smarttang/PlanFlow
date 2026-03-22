//! 每日提醒：获取今日任务，发送邮件（当前为占位实现）

use serde::Deserialize;

#[derive(Debug, Deserialize)]
struct TaskItem {
    id: u64,
    title: Option<String>,
    #[serde(rename = "user_id")]
    user_id: Option<u64>,
}

#[derive(Debug, Deserialize)]
struct ApiListResponse {
    data: Option<Vec<TaskItem>>,
}

pub async fn execute(
    client: &reqwest::Client,
    base_url: &str,
    worker_key: &str,
    date: &str,
) -> Result<String, Box<dyn std::error::Error + Send + Sync>> {
    let url = format!("{}/internal/tasks?date={}", base_url, date);
    let resp = client
        .get(&url)
        .header("X-Worker-Key", worker_key)
        .send()
        .await?;

    if !resp.status().is_success() {
        return Err(format!("获取任务失败: {}", resp.status()).into());
    }

    let api: ApiListResponse = resp.json().await?;
    let tasks = api.data.unwrap_or_default();
    let count = tasks.len();

    // TODO: 实际发送邮件（需 SMTP 配置）
    tracing::info!("今日任务数: {}, 占位：邮件发送待实现", count);

    Ok(format!("今日 {} 个任务，邮件待配置", count))
}
