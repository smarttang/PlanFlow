//! 任务执行逻辑

mod daily_reminder;
mod daily_report;
mod daily_summary;
mod status_reminder;

use serde::Deserialize;
use tracing::{error, info};

#[derive(Debug, Deserialize)]
struct JobResponse {
    code: Option<i32>,
    data: Option<JobData>,
}

#[derive(Debug, Deserialize)]
struct JobData {
    id: u64,
    #[serde(rename = "type")]
    job_type: String,
    payload: String,
    status: String,
}

#[derive(Debug, Deserialize)]
struct ApiResponse<T> {
    code: Option<i32>,
    data: Option<T>,
}

/// 领取任务、执行、标记完成或失败
pub async fn run_job(
    client: &reqwest::Client,
    base_url: &str,
    worker_key: &str,
    job_type: &str,
    date: &str,
) -> Result<(), Box<dyn std::error::Error + Send + Sync>> {
    // 1. 领取任务
    let claim_url = format!("{}/internal/jobs/claim", base_url);
    let claim_body = serde_json::json!({ "type": job_type });
    let resp = client
        .post(&claim_url)
        .header("X-Worker-Key", worker_key)
        .json(&claim_body)
        .send()
        .await?;

    if !resp.status().is_success() {
        let status = resp.status();
        let text = resp.text().await.unwrap_or_default();
        return Err(format!("claim 失败 status={} body={}", status, text).into());
    }

    let job_resp: JobResponse = resp.json().await?;
    let job = match job_resp.data {
        Some(d) if d.status == "pending" => d,
        Some(d) => {
            info!("任务已存在或已处理: id={} status={}", d.id, d.status);
            return Ok(());
        }
        None => return Err("claim 返回无 data".into()),
    };

    info!("领取任务 id={} type={}", job.id, job.job_type);

    // 2. 执行
    let result = match job_type {
        "daily_reminder" => daily_reminder::execute(client, base_url, worker_key, date).await,
        "daily_summary" => daily_summary::execute(client, base_url, worker_key, date).await,
        "daily_report" => daily_report::execute(client, base_url, worker_key, date).await,
        "status_reminder" => status_reminder::execute(client, base_url, worker_key, date).await,
        _ => Err(format!("未知任务类型: {}", job_type).into()),
    };

    // 3. 标记完成或失败
    let complete_url = format!("{}/internal/jobs/{}/complete", base_url, job.id);
    let fail_url = format!("{}/internal/jobs/{}/fail", base_url, job.id);

    match result {
        Ok(msg) => {
            let _ = client
                .post(&complete_url)
                .header("X-Worker-Key", worker_key)
                .json(&serde_json::json!({ "result": msg }))
                .send()
                .await;
            info!("任务 {} 已完成", job.id);
        }
        Err(e) => {
            error!("任务执行错误: {}", e);
            let _ = client
                .post(&fail_url)
                .header("X-Worker-Key", worker_key)
                .json(&serde_json::json!({ "error": e.to_string() }))
                .send()
                .await;
        }
    }

    Ok(())
}
