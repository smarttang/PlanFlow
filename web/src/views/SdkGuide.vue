<template>
  <div class="sdk-guide-page animate-enter">
    <header class="sdk-page-header">
      <h1 class="sdk-page-title">Agent SDK 使用指引</h1>
      <p class="sdk-page-desc">选择语言查看安装步骤与完整 Demo，快速接入比瓴智能体安全平台</p>
    </header>

    <div class="sdk-guide">
      <aside class="sdk-nav">
        <div class="sdk-nav-card">
          <h3 class="sdk-nav-title">语言导航</h3>
          <nav class="sdk-nav-list">
            <a
              v-for="item in sdkItems"
              :key="item.id"
              :href="`#${item.id}`"
              class="sdk-nav-item"
              :class="{ active: currentId === item.id }"
              @click.prevent="scrollTo(item.id)"
            >
              <span class="sdk-nav-icon" :class="'lang-' + item.id">{{ item.badge }}</span>
              <span class="sdk-nav-label">{{ item.name }}</span>
            </a>
          </nav>
        </div>
      </aside>
      <main class="sdk-content">
        <section v-for="item in sdkItems" :key="item.id" :id="item.id" class="sdk-section">
          <div class="sdk-section-card page-card card-primary">
            <div class="sdk-section-header">
              <span class="sdk-section-badge" :class="'lang-' + item.id">{{ item.badge }}</span>
              <h2 class="sdk-section-title">{{ item.name }} SDK</h2>
            </div>
            <div v-html="item.installHtml" class="sdk-block"></div>
            <div class="sdk-demo-wrap">
              <h3 class="sdk-subtitle">
                <span class="sdk-subtitle-icon">◉</span>
                完整 Demo 示例
              </h3>
              <div class="sdk-code-wrap">
                <pre class="sdk-code"><code>{{ item.demoCode }}</code></pre>
              </div>
            </div>
          </div>
        </section>
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const currentId = ref('python')

const sdkItems = [
  {
    id: 'python',
    name: 'Python',
    badge: 'Py',
    installHtml: `
      <h4>1. 安装依赖</h4>
      <pre><code>pip install -r requirements.txt</code></pre>
      <p>requirements.txt 内容：<code>httpx>=0.25.0</code></p>
      <h4>2. 环境变量</h4>
      <ul>
        <li><code>PROXY_URL</code>：Proxy 地址，默认 <code>http://localhost:9000</code></li>
        <li><code>MODEL</code>：模型名，如 <code>qwen3:1.7b</code></li>
      </ul>
      <h4>3. 使用方式</h4>
      <p>导入 <code>chat</code> 和 <code>SecurityBlockedError</code>，调用 <code>chat()</code> 发送消息。</p>
    `,
    demoCode: `#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""测试智能体 test001 - 通过 Proxy 调用 LLM"""
import os
import sys
from sdk import chat, SecurityBlockedError

AGENT_ID = "test001"
AGENT_NAME = "TestAgent001"
PROXY_URL = os.getenv("PROXY_URL", "http://localhost:9000")

def main():
    model = os.getenv("MODEL", "qwen3:1.7b")
    user_input = sys.argv[1] if len(sys.argv) > 1 else "你好，请简单介绍一下你自己"

    print(f"[test001] 请求 Proxy: {PROXY_URL}")
    print(f"[test001] 输入: {user_input}")
    print("-" * 40)

    try:
        content = chat(
            messages=[{"role": "user", "content": user_input}],
            proxy_url=PROXY_URL,
            agent_id=AGENT_ID,
            agent_name=AGENT_NAME,
            model=model,
        )
        print(f"[test001] 回复: {content}")
        return 0
    except SecurityBlockedError:
        print("[test001] 内容被安全策略拦截 (403)")
        return 1
    except Exception as e:
        print(f"[test001] 错误: {type(e).__name__}: {e}")
        return 1

if __name__ == "__main__":
    sys.exit(main())`,
  },
  {
    id: 'go',
    name: 'Go',
    badge: 'Go',
    installHtml: `
      <h4>1. 安装依赖</h4>
      <pre><code>cd sdks/go && go mod tidy</code></pre>
      <h4>2. 环境变量</h4>
      <ul>
        <li><code>PROXY_URL</code>：Proxy 地址，默认 <code>http://localhost:9000</code></li>
      </ul>
      <h4>3. 使用方式</h4>
      <p>导入 <code>agent-sdk-go</code>，调用 <code>sdk.Chat()</code> 发送消息。</p>
    `,
    demoCode: `package main

import (
    "fmt"
    "os"
    "time"
    "agent-sdk-go"
)

func main() {
    agentID := "test001"
    agentName := "TestAgent001"
    proxyURL := os.Getenv("PROXY_URL")
    if proxyURL == "" {
        proxyURL = "http://localhost:9000"
    }
    userInput := "你好，请简单介绍一下你自己"
    if len(os.Args) > 1 {
        userInput = os.Args[1]
    }

    fmt.Printf("[test001] 请求 Proxy: %s\\n", proxyURL)
    fmt.Printf("[test001] 输入: %s\\n", userInput)
    fmt.Println("----------------------------------------")

    content, err := sdk.Chat(
        []map[string]interface{}{{"role": "user", "content": userInput}},
        proxyURL, agentID, agentName, "gpt-3.5-turbo", 90*time.Second,
    )
    if err != nil {
        if _, ok := err.(*sdk.SecurityBlockedError); ok {
            fmt.Println("[test001] 内容被安全策略拦截 (403)")
        } else {
            fmt.Printf("[test001] 错误: %v\\n", err)
        }
        os.Exit(1)
    }
    fmt.Printf("[test001] 回复: %s\\n", content)
}`,
  },
  {
    id: 'java',
    name: 'Java',
    badge: 'Jv',
    installHtml: `
      <h4>1. 构建</h4>
      <pre><code>cd sdks/java && ./gradlew build</code></pre>
      <h4>2. 环境变量</h4>
      <ul>
        <li><code>PROXY_URL</code>：Proxy 地址，默认 <code>http://localhost:9000</code></li>
        <li><code>MODEL</code>：模型名</li>
      </ul>
      <h4>3. 使用方式</h4>
      <p>调用 <code>AgentSdk.chat()</code> 发送消息，捕获 <code>SecurityBlockedError</code> 处理拦截。</p>
    `,
    demoCode: `package com.agent.sdk;

import java.util.*;

public class Test001 {
    public static void main(String[] args) {
        String agentId = "test001";
        String agentName = "TestAgent001";
        String proxyUrl = System.getenv("PROXY_URL");
        if (proxyUrl == null || proxyUrl.isEmpty()) proxyUrl = "http://localhost:9000";
        String model = System.getenv("MODEL");
        if (model == null || model.isEmpty()) model = "gpt-3.5-turbo";
        String userInput = args.length > 0 ? args[0] : "你好，请简单介绍一下你自己";

        System.out.println("[test001] 请求 Proxy: " + proxyUrl);
        System.out.println("[test001] 输入: " + userInput);
        System.out.println("----------------------------------------");

        List<Map<String, Object>> messages = new ArrayList<>();
        Map<String, Object> m = new HashMap<>();
        m.put("role", "user");
        m.put("content", userInput);
        messages.add(m);

        try {
            String content = AgentSdk.chat(messages, proxyUrl, agentId, agentName, model, 90);
            System.out.println("[test001] 回复: " + content);
        } catch (AgentSdk.SecurityBlockedError e) {
            System.out.println("[test001] 内容被安全策略拦截 (403)");
            System.exit(1);
        } catch (Exception e) {
            System.out.println("[test001] 错误: " + e.getClass().getSimpleName() + " - " + e.getMessage());
            System.exit(1);
        }
    }
}`,
  },
  {
    id: 'cpp',
    name: 'C++',
    badge: 'C++',
    installHtml: `
      <h4>1. 依赖</h4>
      <p>需要 libcurl、nlohmann/json。Ubuntu: <code>apt install libcurl4-openssl-dev nlohmann-json3-dev</code></p>
      <h4>2. 构建</h4>
      <pre><code>cd sdks/cpp && mkdir build && cd build && cmake .. && make</code></pre>
      <h4>3. 环境变量</h4>
      <ul>
        <li><code>PROXY_URL</code>：Proxy 地址，默认 <code>http://localhost:9000</code></li>
      </ul>
    `,
    demoCode: `#include "sdk.hpp"
#include <iostream>
#include <cstdlib>

int main(int argc, char* argv[]) {
  std::string agent_id = "test001";
  std::string agent_name = "TestAgent001";
  const char* pu = std::getenv("PROXY_URL");
  std::string proxy_url = pu ? pu : "http://localhost:9000";
  std::string user_input = (argc > 1) ? argv[1] : "你好，请简单介绍一下你自己";

  std::cout << "[test001] 请求 Proxy: " << proxy_url << "\\n";
  std::cout << "[test001] 输入: " << user_input << "\\n";
  std::cout << "----------------------------------------\\n";

  std::vector<std::map<std::string, std::string>> messages;
  messages.push_back({{"role", "user"}, {"content", user_input}});

  try {
    std::string content = agent::chat(
        messages, proxy_url, agent_id, agent_name, "gpt-3.5-turbo", 90.0);
    std::cout << "[test001] 回复: " << content << "\\n";
    return 0;
  } catch (const agent::SecurityBlockedError& e) {
    std::cout << "[test001] 内容被安全策略拦截 (403)\\n";
    return 1;
  } catch (const std::exception& e) {
    std::cout << "[test001] 错误: " << e.what() << "\\n";
    return 1;
  }
}`,
  },
  {
    id: 'rust',
    name: 'Rust',
    badge: 'Rs',
    installHtml: `
      <h4>1. 构建</h4>
      <pre><code>cd sdks/rust && cargo build --release</code></pre>
      <h4>2. 运行 Demo</h4>
      <pre><code>cargo run --bin test001</code></pre>
      <h4>3. 环境变量</h4>
      <ul>
        <li><code>PROXY_URL</code>：Proxy 地址，默认 <code>http://localhost:9000</code></li>
        <li><code>MODEL</code>：模型名</li>
      </ul>
    `,
    demoCode: `use agent_sdk_rust::{chat, SecurityBlockedError};
use std::collections::HashMap;

#[tokio::main]
async fn main() {
    let agent_id = "test001";
    let agent_name = "TestAgent001";
    let proxy_url = std::env::var("PROXY_URL")
        .unwrap_or_else(|_| "http://localhost:9000".to_string());
    let model = std::env::var("MODEL")
        .unwrap_or_else(|_| "gpt-3.5-turbo".to_string());
    let user_input = std::env::args()
        .nth(1)
        .unwrap_or_else(|| "你好，请简单介绍一下你自己".to_string());

    println!("[test001] 请求 Proxy: {}", proxy_url);
    println!("[test001] 输入: {}", user_input);
    println!("----------------------------------------");

    let mut msg = HashMap::new();
    msg.insert("role".to_string(), "user".to_string());
    msg.insert("content".to_string(), user_input.clone());
    let messages = vec![msg];

    match chat(&messages, Some(&proxy_url), agent_id, Some(agent_name), &model, 90).await {
        Ok(content) => println!("[test001] 回复: {}", content),
        Err(e) => {
            if e.downcast_ref::<SecurityBlockedError>().is_some() {
                println!("[test001] 内容被安全策略拦截 (403)");
            } else {
                println!("[test001] 错误: {}", e);
            }
            std::process::exit(1);
        }
    }
}`,
  },
]

function scrollTo(id) {
  currentId.value = id
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth' })
}

function onScroll() {
  const sections = sdkItems.map((i) => document.getElementById(i.id))
  for (let i = sections.length - 1; i >= 0; i--) {
    const el = sections[i]
    if (el) {
      const rect = el.getBoundingClientRect()
      if (rect.top <= 120) {
        currentId.value = sdkItems[i].id
        break
      }
    }
  }
}

onMounted(() => {
  const hash = window.location.hash.slice(1)
  if (hash && sdkItems.some((i) => i.id === hash)) {
    currentId.value = hash
    scrollTo(hash)
  }
  window.addEventListener('scroll', onScroll, { passive: true })
})
onUnmounted(() => {
  window.removeEventListener('scroll', onScroll)
})
</script>

<style scoped>
.sdk-guide-page {
  display: flex;
  flex-direction: column;
  gap: 28px;
  padding-bottom: 48px;
}

.sdk-page-header {
  margin-bottom: 8px;
}

.sdk-page-title {
  font-size: 26px;
  font-weight: 700;
  color: var(--text-primary);
  margin: 0 0 8px;
  letter-spacing: -0.02em;
}

.sdk-page-desc {
  font-size: 15px;
  color: var(--text-secondary);
  line-height: 1.5;
  margin: 0;
}

.sdk-guide {
  display: flex;
  gap: 28px;
  align-items: flex-start;
}

.sdk-nav {
  width: 220px;
  flex-shrink: 0;
  position: sticky;
  top: 88px;
}

.sdk-nav-card {
  background: var(--bg-card);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  border-radius: var(--radius-card);
  border: 1px solid var(--border-primary);
  box-shadow: var(--shadow-card);
  padding: 20px;
}

.sdk-nav-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  margin: 0 0 16px;
}

.sdk-nav-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.sdk-nav-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  border-radius: var(--radius-input);
  color: var(--text-secondary);
  text-decoration: none;
  font-size: 14px;
  font-weight: 500;
  transition: background var(--transition-fast), color var(--transition-fast), transform var(--transition-fast);
}

.sdk-nav-item:hover {
  background: var(--bg-input);
  color: var(--text-primary);
}

.sdk-nav-item.active {
  background: linear-gradient(135deg, rgba(77, 162, 158, 0.18), rgba(61, 138, 134, 0.12));
  color: var(--color-primary);
  border: 1px solid var(--border-hover);
}

.sdk-nav-icon {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 700;
  flex-shrink: 0;
}

.sdk-nav-icon.lang-python { background: #3776ab; color: #fff; }
.sdk-nav-icon.lang-go { background: #00add8; color: #fff; }
.sdk-nav-icon.lang-java { background: #ed8b00; color: #fff; }
.sdk-nav-icon.lang-cpp { background: #00599c; color: #fff; }
.sdk-nav-icon.lang-rust { background: #dea584; color: #000; }

.sdk-content {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.sdk-section {
  scroll-margin-top: 88px;
}

.sdk-section-card {
  padding: 28px;
}

.sdk-section-header {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 24px;
  padding-bottom: 20px;
  border-bottom: 1px solid var(--border-secondary);
}

.sdk-section-badge {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  font-weight: 700;
  flex-shrink: 0;
}

.sdk-section-badge.lang-python { background: #3776ab; color: #fff; }
.sdk-section-badge.lang-go { background: #00add8; color: #fff; }
.sdk-section-badge.lang-java { background: #ed8b00; color: #fff; }
.sdk-section-badge.lang-cpp { background: #00599c; color: #fff; }
.sdk-section-badge.lang-rust { background: #dea584; color: #000; }

.sdk-section-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0;
}

.sdk-block {
  font-size: 14px;
  color: var(--text-secondary);
  line-height: 1.7;
  margin-bottom: 24px;
}

.sdk-block :deep(h4) {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 18px 0 8px;
}

.sdk-block :deep(h4:first-child) {
  margin-top: 0;
}

.sdk-block :deep(p) {
  margin: 0 0 8px;
}

.sdk-block :deep(ul) {
  margin: 8px 0;
  padding-left: 20px;
}

.sdk-block :deep(li) {
  margin: 4px 0;
}

.sdk-block :deep(pre) {
  background: var(--bg-input);
  padding: 14px 18px;
  border-radius: var(--radius-input);
  overflow-x: auto;
  margin: 10px 0;
  border: 1px solid var(--border-secondary);
}

.sdk-block :deep(code) {
  font-family: var(--font-code);
  font-size: 13px;
}

.sdk-demo-wrap {
  margin-top: 8px;
}

.sdk-subtitle {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 14px;
}

.sdk-subtitle-icon {
  color: var(--color-primary);
  font-size: 10px;
}

.sdk-code-wrap {
  background: #0f172a;
  border-radius: var(--radius-input);
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.06);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.sdk-code {
  padding: 20px 24px;
  overflow-x: auto;
  font-size: 13px;
  line-height: 1.6;
  margin: 0;
}

.sdk-code code {
  font-family: var(--font-code);
  color: #e2e8f0;
  white-space: pre;
}
</style>
