/**
 * 集成中心：智能体 Agent、工具列表（预留，当前为假数据）
 */

/** 获取智能体列表 */
export async function getAgentList() {
  // TODO: 对接真实 API（如 GET /api/agents）
  await new Promise((r) => setTimeout(r, 300))
  return [
    { id: '1', name: '默认智能体', model: 'anthropic/claude-opus-4-5', status: 'running', desc: '主对话智能体' },
    { id: '2', name: '子任务智能体', model: '同上', status: 'running', desc: '后台子任务执行' },
  ]
}

/** 获取工具列表 */
export async function getToolList() {
  // TODO: 对接真实 API（如 GET /api/tools）
  await new Promise((r) => setTimeout(r, 300))
  return [
    { id: 'read_file', name: 'read_file', category: '文件', desc: '读取工作区文件' },
    { id: 'write_file', name: 'write_file', category: '文件', desc: '写入文件' },
    { id: 'edit_file', name: 'edit_file', category: '文件', desc: '编辑文件片段' },
    { id: 'list_dir', name: 'list_dir', category: '文件', desc: '列出目录' },
    { id: 'exec', name: 'exec', category: 'Shell', desc: '执行 shell 命令' },
    { id: 'web_search', name: 'web_search', category: 'Web', desc: '网页搜索' },
    { id: 'web_fetch', name: 'web_fetch', category: 'Web', desc: '抓取网页内容' },
    { id: 'message', name: 'message', category: '消息', desc: '向频道发送消息' },
    { id: 'spawn', name: 'spawn', category: '任务', desc: '派发子智能体任务' },
  ]
}
