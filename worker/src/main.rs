// PlanFlow Worker - 异步任务执行
// 轮询 Backend 任务队列，执行每日提醒、日报总结等

mod jobs;

use chrono::Timelike;
use std::env;
use std::time::Duration;
use tracing::{error, info};

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error + Send + Sync>> {
    dotenvy::dotenv().ok();
    tracing_subscriber::fmt()
        .with_env_filter(
            tracing_subscriber::EnvFilter::try_from_default_env()
                .unwrap_or_else(|_| "planflow_worker=info".into()),
        )
        .init();

    let backend_url = env::var("BACKEND_URL").unwrap_or_else(|_| "http://localhost:8080".to_string());
    let worker_key = env::var("WORKER_API_KEY").unwrap_or_else(|_| "worker-default-key".to_string());
    let poll_interval = Duration::from_secs(60);

    info!("PlanFlow Worker 启动");
    info!("Backend URL: {}", backend_url);
    info!("轮询间隔: {:?}", poll_interval);

    let client = reqwest::Client::new();
    let base_url = format!("{}/api/v1", backend_url);

    loop {
        // 健康检查
        match client.get(format!("{}/health", backend_url)).send().await {
            Ok(resp) if resp.status().is_success() => {}
            Ok(resp) => error!("Backend 健康检查失败: status={}", resp.status()),
            Err(e) => error!("Backend 连接失败: {}", e),
        }

        // 按当前时间决定要执行的任务类型
        let now = chrono::Local::now();
        let hour = now.hour();
        let date = now.format("%Y-%m-%d").to_string();

        let job_types: Vec<&str> = if (8..=9).contains(&hour) {
            vec!["daily_reminder"]
        } else if hour == 10 {
            vec!["status_reminder"]
        } else if (18..=19).contains(&hour) {
            vec!["daily_summary"]
        } else if (20..=21).contains(&hour) {
            vec!["daily_report"]
        } else {
            vec![]
        };

        for job_type in job_types {
            if let Err(e) = jobs::run_job(&client, &base_url, &worker_key, job_type, &date).await {
                error!("任务 {} 执行失败: {}", job_type, e);
            }
        }

        tokio::time::sleep(poll_interval).await;
    }
}
