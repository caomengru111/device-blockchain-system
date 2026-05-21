from flask import Flask, request, jsonify
import logging
import os
import requests
import json

app = Flask(__name__)
logger = logging.getLogger(__name__)

_BASE_DIR = os.path.dirname(os.path.abspath(__file__))


@app.route("/", methods=["GET"])
def root():
    """浏览器直接访问 :5001/ 时返回说明（非错误）；RAG 接口为 POST /ai/insurance_rag"""
    return (
        jsonify(
            {
                "service": "fabric-mims ai_server",
                "rag_endpoint": "POST /ai/insurance_rag",
                "note": "根路径无页面属正常，请由业务后端调用 RAG 接口。",
            }
        ),
        200,
    )

# DeepSeek API Key 获取顺序：1) 环境变量 DEEPSEEK_API_KEY  2) 下面本地常量（仅方便本机调试）
# 「export DEEPSEEK_API_KEY=sk-xxx」含义：在终端里给**当前会话**设置环境变量，python 子进程能读到；
# 关掉终端或新开一个窗口后要重新 export。不写 export、也不填下面常量时，会报错提示未配置 Key。

LOCAL_DEEPSEEK_API_KEY = "LOCAL_DEEPSEEK_API_KEY"  


def _deepseek_api_key():
    key = (os.environ.get("DEEPSEEK_API_KEY") or LOCAL_DEEPSEEK_API_KEY or "").strip()
    if not key:
        raise RuntimeError(
            "未配置 DeepSeek Key：请在终端执行 export DEEPSEEK_API_KEY=sk-... "
            "或在 app.py 里填写 LOCAL_DEEPSEEK_API_KEY（勿提交仓库）"
        )
    return key


# 读取保险规则文件（相对 app.py 所在目录，避免工作目录不对时找不到文件）
def load_insurance_rules():
    path = os.path.join(_BASE_DIR, "insurance_rules.txt")
    with open(path, "r", encoding="utf-8") as f:
        return f.read()


def call_deepseek_chat(prompt: str) -> str:
    url = "https://api.deepseek.com/v1/chat/completions"
    headers = {
        "Authorization": f"Bearer {_deepseek_api_key()}",
        "Content-Type": "application/json",
    }
    payload = {
        "model": "deepseek-chat",
        "messages": [
            {"role": "system", "content": "你是保险审核助手，只根据提供的规则和数据回答。"},
            {"role": "user", "content": prompt},
        ],
        "temperature": 0.1,
    }
    resp = requests.post(url, headers=headers, json=payload, timeout=120)
    text = resp.text or ""
    if resp.status_code != 200:
        raise RuntimeError(
            f"DeepSeek HTTP {resp.status_code}: {text[:800]}"
        )
    try:
        result = resp.json()
    except json.JSONDecodeError as e:
        raise RuntimeError(f"DeepSeek 返回非 JSON: {text[:500]}") from e
    try:
        return result["choices"][0]["message"]["content"].strip()
    except (KeyError, IndexError, TypeError) as e:
        raise RuntimeError(f"DeepSeek 响应结构异常: {result!r}") from e

# RAG 保险报销智能查询接口
@app.route("/ai/insurance_rag", methods=["POST"])
def insurance_rag():
    data = request.get_json(silent=True) or {}
    record = data.get("record", {})

    # 1. 从 txt 读取规则（RAG-Retrieval）
    rules = load_insurance_rules()

    # 2. 构造 RAG 提示词（RAG-Augmented）
    prompt = f"""
你是专业的保险智能审核助手，请严格依据以下保险规则和检测记录，判断是否可以报销。

====================
保险规则：
{rules}
====================

检测记录信息：
{json.dumps(record, ensure_ascii=False, indent=2)}

用户问题：该检测记录是否在保险报销范围内？

请直接给出结论，并说明原因。
"""

    # 3. 调用大模型生成回答（RAG-Generation）
    try:
        answer = call_deepseek_chat(prompt)
    except Exception as e:
        logger.exception("insurance_rag 调用模型失败")
        return jsonify({"error": str(e), "answer": ""}), 500

    return jsonify({"answer": answer})

if __name__ == "__main__":
    logging.basicConfig(level=logging.INFO)
    app.run(host="0.0.0.0", port=5001, debug=True)