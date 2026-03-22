//! 每日总结：获取当日完成任务，调用 Ollama 生成总结（当前为占位实现）

use serde::Deserialize;

#[derive(Debug, Deserialize)]
struct CompletedItem {
    id: u64,
    title: Option<String>,
    #[serde(rename = "project_name")]
    project_name: Option<String>,
    #[serde(rename = "completed_at")]
    completed_at: Option<String>,
}

#[derive(Debug, Deserialize)]
struct ApiListResponse {
    data: Option<Vec<CompletedItem>>,
}

pub async fn execute(
    client: &reqwest::Client,
    base_url: &str,
    worker_key: &str,
    date: &str,
) -> Result<String, Box<dyn std::error::Error + Send + Sync>> {
    let url = format!("{}/internal/completed?date={}", base_url, date);
    let resp = client
        .get(&url)
        .header("X-Worker-Key", worker_key)
        .send()
        .await?;

    if !resp.status().is_success() {
        return Err(format!("获取完成任务失败: {}", resp.status()).into());
    }

    let api: ApiListResponse = resp.json().await?;
    let list = api.data.unwrap_or_default();
    let count = list.len();

    // TODO: 调用 Ollama 生成总结、发送邮件
    let ollama_url = std::env::var("OLLAMA_BASE_URL").unwrap_or_else(|_| "http://localhost:11434".to_string());
    tracing::info!(
        "当日完成 {} 项，Ollama: {}，占位：AI 总结待实现",
        count,
        ollama_url
    );

    Ok(format!("当日完成 {} 项，AI 总结待配置", count))
}
