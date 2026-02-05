# AI新闻智能分析系统设计文档

## 1. 项目概述
本项目旨在构建一个基于大语言模型（LLM）的新闻聚合与分析平台。用户可以通过RSS订阅感兴趣的新闻源，系统自动抓取新闻内容，并利用AI模型对新闻进行深度分析（如摘要生成、情感倾向分析、实体提取等），帮助用户高效获取高价值信息。

## 2. 系统架构

系统采用 **B/S (Browser/Server)** 架构，前后端分离设计。

### 2.1 架构图示 (逻辑视图)
```mermaid
graph TD
    User[用户 (Web/Mobile)] --> Frontend[前端应用 (Vue/React)]
    Frontend --> API_Gateway[API 网关 / Nginx]
    API_Gateway --> Backend[后端服务 (Go/Gin)]
    
    subgraph "后端核心模块"
        Backend --> RSS_Service[RSS 订阅与抓取服务]
        Backend --> News_Service[新闻管理服务 (CRUD)]
        Backend --> Analysis_Service[AI 分析服务]
    end
    
    subgraph "数据存储 & 消息队列"
        RSS_Service --> DB[(关系型数据库 PostgreSQL/MySQL)]
        News_Service --> DB
        Analysis_Service --> DB
        RSS_Service --> MQ[消息队列 (Redis/RabbitMQ)]
        MQ --> Analysis_Worker[异步分析 Worker]
    end
    
    subgraph "AI 能力"
        Analysis_Worker --> LLM_Provider[大模型接口 (OpenAI/DeepSeek/Local LLM)]
    end
```

### 2.2 核心组件
1.  **前端 (Frontend)**: 负责展示新闻列表、分析报告、订阅管理界面。
2.  **后端 API (Backend API)**: 处理业务逻辑，提供RESTful API。
3.  **任务调度器 (Scheduler)**: 定时触发RSS抓取任务。
4.  **消息队列 (Task Queue)**: 缓冲抓取到的新闻，削峰填谷，异步触发AI分析。
5.  **AI Worker**: 消费队列中的新闻，调用大模型进行分析并回写数据库。

## 3. 技术选型 (建议)

| 模块 | 技术栈 | 理由 |
| :--- | :--- | :--- |
| **前端** | Vue 3 + Element Plus / React + Ant Design | 主流框架，生态丰富，适合毕设快速开发 |
| **后端** | Go (Gin / Echo) | 高性能，高并发，编译型语言，适合构建高效后端 |
| **数据库** | PostgreSQL / MySQL | 存储结构化数据（用户、订阅、新闻元数据） |
| **RSS解析** | gofeed (Go库) | 强大的RSS/Atom解析库 |
| **任务队列** | Asynq (Redis) / Go Channels | 处理耗时的AI分析任务和定时抓取任务 |
| **大模型** | OpenAI API / LangChain / Ollama | 灵活接入各种大模型能力 |

## 4. 功能模块设计

### 4.1 新闻订阅模块 (RSS Subscription)
*   **功能**:
    *   添加/删除/修改 RSS 源地址。
    *   展示已订阅源列表。
    *   **定时抓取**: 后台定时任务（如每小时）轮询RSS源，解析新发布的文章。
*   **核心逻辑**:
    1.  遍历订阅源列表。
    2.  请求RSS URL，解析XML。
    3.  比对数据库去重（基于Link或GUID）。
    4.  新文章入库，并推送到待分析队列。

### 4.2 新闻管理模块 (News CRUD)
*   **功能**:
    *   **列表展示**: 分页、按时间/来源/分类筛选。
    *   **详情查看**: 阅读新闻原文及AI分析结果。
    *   **删除/收藏**: 用户对新闻的交互操作。
    *   **搜索**: 基于标题或内容的关键词搜索。

### 4.3 AI 分析模块 (Core Feature)
*   **触发机制**: 新闻入库后自动触发，或用户手动点击“深入分析”。
*   **分析维度**:
    1.  **一句话摘要**: 生成50-100字的精简摘要。
    2.  **关键实体提取**: 提取人名、地名、机构名。
    3.  **情感分析**: 判断新闻是正面、负面还是中性。
    4.  **分类打标**: 自动归类（科技、财经、政治等）。
    5.  **观点总结**: 提取文章中的核心观点。
*   **Prompt 设计示例**:
    > "你是一个专业的新闻分析师。请阅读以下新闻内容，并输出JSON格式的分析报告，包含：summary（摘要），sentiment（情感），keywords（关键词列表），category（分类）。\n\n新闻内容：{content}"

## 5. 数据库设计 (ER简述)

### 5.1 `feeds` (订阅源表)
| 字段名 | 类型 | 说明 |
| :--- | :--- | :--- |
| id | Int, PK | 主键 |
| name | Varchar | 源名称 (e.g. 36Kr) |
| url | Varchar | RSS地址 |
| last_fetched_at | Datetime | 上次抓取时间 |
| is_active | Boolean | 是否启用 |

### 5.2 `news` (新闻表)
| 字段名 | 类型 | 说明 |
| :--- | :--- | :--- |
| id | Int, PK | 主键 |
| feed_id | Int, FK | 关联订阅源 |
| title | Varchar | 标题 |
| link | Varchar | 原文链接 (Unique) |
| content | Text | 正文内容 (清洗后) |
| published_at | Datetime | 发布时间 |
| created_at | Datetime | 抓取入库时间 |

### 5.3 `news_analysis` (分析结果表)
| 字段名 | 类型 | 说明 |
| :--- | :--- | :--- |
| id | Int, PK | 主键 |
| news_id | Int, FK | 关联新闻 |
| summary | Text | AI摘要 |
| sentiment | Varchar | 情感倾向 |
| keywords | JSON | 关键词数组 |
| embedding | Vector | (可选) 向量数据，用于RAG检索 |

## 6. 接口设计 (RESTful API)

*   `GET /api/feeds` - 获取订阅列表
*   `POST /api/feeds` - 添加订阅
*   `POST /api/feeds/refresh` - 手动触发刷新
*   `GET /api/news` - 获取新闻列表 (支持分页, filter)
*   `GET /api/news/{id}` - 获取新闻详情 (含分析结果)
*   `POST /api/news/{id}/analyze` - 重新触发分析

## 7. 开发计划建议

1.  **阶段一：基础框架搭建**
    *   搭建Go (Gin) 后端 + 数据库连接 (GORM)。
    *   实现RSS源的CRUD。
2.  **阶段二：爬虫与数据采集**
    *   集成 `gofeed`。
    *   实现定时抓取逻辑 (Cron)，数据入库。
3.  **阶段三：AI 对接**
    *   接入大模型API。
    *   设计Prompt，实现分析流程。
4.  **阶段四：前端开发与整合**
    *   开发Web界面，展示数据。
    *   联调接口。

