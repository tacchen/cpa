---
name: tech-stack-specification
description: 提供基于 GORM + Vue + PostgreSQL 的全栈项目技术规范，涵盖模型定义、组件开发、数据库设计和API交互标准。适用于确保代码一致性和团队协作效率。
---

# 技术栈规范技能 (Tech Stack Specification Skill)

## 概述

本技能包为基于 **GORM + Vue + PostgreSQL** 的全栈项目提供标准化技术规范，旨在确保代码一致性、可维护性与团队协作效率。适用于从项目初始化到持续迭代的全生命周期。

---

## 1. GORM 模型定义最佳实践

### 1.1 基础结构
- 所有模型必须嵌入 `gorm.Model`（或自定义基础模型），包含标准字段：
  ```go
  type BaseModel struct {
      ID        uint           `gorm:"primaryKey"`
      CreatedAt time.Time
      UpdatedAt time.Time
      DeletedAt gorm.DeletedAt `gorm:"index"` // 软删除
  }
  ```
- 使用 `TableName()` 方法显式指定表名，避免自动复数化歧义：
  ```go
  func (User) TableName() string { return "users" }
  ```

### 1.2 字段定义
- 显式声明数据库列标签（`column`, `type`, `size`, `not null`, `default` 等）。
- 外键字段命名规范：`{关联模型}_id`（如 `user_id`）。
- 枚举类型使用字符串而非整数，提高可读性与可维护性。
- 敏感字段（如密码）禁止在 JSON 序列化中暴露（使用 `json:"-"`）。

### 1.3 关联关系
- 使用 `Preload` 或 `Joins` 显式加载关联数据，避免 N+1 问题。
- 一对多/多对多关系使用切片指针（`[]*Model`）提升性能。
- 多对多中间表需显式建模（如 `UserRole`），便于扩展元数据。

### 1.4 查询封装
- 将复杂查询封装为方法（如 `FindByEmail(ctx context.Context, email string) (*User, error)`）。
- 使用作用域（Scopes）复用查询逻辑：
  ```go
  func Active(db *gorm.DB) *gorm.DB {
      return db.Where("active = ?", true)
  }
  // 使用: db.Scopes(Active).Find(&users)
  ```

---

## 2. Vue 组件结构与状态管理规范

### 2.1 组件结构
- 采用 **单文件组件 (SFC)** 格式（`.vue`）。
- 目录结构按功能模块组织：
  ```
  src/
  ├── views/          # 页面级组件
  ├── components/     # 可复用 UI 组件
  ├── composables/    # 组合式函数（逻辑复用）
  └── stores/         # 状态管理
  ```

### 2.2 组件开发规范
- 使用 `<script setup>` 语法（Composition API）。
- Props 必须显式声明类型与默认值：
  ```ts
  const props = defineProps({
    userId: { type: Number, required: true },
    editable: { type: Boolean, default: false }
  })
  ```
- 事件命名使用 kebab-case（`update:user`），避免原生事件冲突。
- 样式作用域：默认使用 `scoped`，全局样式放入 `assets/styles/`。

### 2.3 状态管理（Pinia）
- 每个业务域对应一个 Store（如 `userStore`, `productStore`）。
- Store 结构：
  ```ts
  // stores/user.ts
  export const useUserStore = defineStore('user', {
    state: () => ({ /* ... */ }),
    getters: { /* computed */ },
    actions: { /* async/sync logic */ }
  })
  ```
- 异步操作统一在 `actions` 中处理，返回 Promise 便于调用方控制流程。
- 避免在组件内直接修改 store 状态，始终通过 action 触发变更。

---

## 3. PostgreSQL 数据库设计原则

### 3.1 命名规范
- 表名、列名使用 **小写 + 下划线**（`snake_case`）。
- 主键统一命名为 `id`（类型 `BIGSERIAL` 或 `UUID`）。
- 外键列名格式：`{table_name}_id`（如 `user_id`）。
- 布尔字段以 `is_` 或 `has_` 开头（如 `is_active`, `has_verified_email`）。

### 3.2 数据类型选择
- 字符串：`TEXT`（无长度限制）或 `VARCHAR(n)`（明确长度约束）。
- 数值：优先使用 `NUMERIC`（精确计算）或 `INTEGER`/`BIGINT`。
- 时间：`TIMESTAMPTZ`（带时区）。
- 枚举：使用 `ENUM` 类型或外键关联字典表（推荐后者，便于扩展）。

### 3.3 索引与性能
- 外键列必须建立索引。
- 高频查询字段（如 `email`, `status`）添加 B-tree 索引。
- 模糊搜索字段考虑 `GIN` 索引（配合 `pg_trgm` 扩展）。
- 避免过度索引，定期使用 `EXPLAIN ANALYZE` 优化慢查询。

### 3.4 约束与完整性
- 启用外键约束（`ON DELETE CASCADE/SET NULL` 需谨慎）。
- 非空字段使用 `NOT NULL`。
- 唯一性约束通过 `UNIQUE` 索引实现。
- 使用检查约束（`CHECK`）保证业务规则（如 `price > 0`）。

---

## 4. 前后端 API 交互标准

### 4.1 接口设计（RESTful 风格）
- 资源路径使用复数名词（`/api/v1/users`）。
- 动词语义：
  - `GET /users` → 列表
  - `POST /users` → 创建
  - `GET /users/:id` → 详情
  - `PUT /users/:id` → 全量更新
  - `PATCH /users/:id` → 部分更新
  - `DELETE /users/:id` → 删除

### 4.2 请求/响应格式
- **请求体**：JSON 格式，字段命名 `camelCase`。
- **响应体**：统一结构：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": { /* 业务数据 */ }
  }
  ```
- 错误响应：
  ```json
  {
    "code": 400,
    "message": "Invalid email format",
    "errors": { "email": ["invalid format"] }
  }
  ```

### 4.3 认证与安全
- 使用 JWT Bearer Token（`Authorization: Bearer <token>`）。
- 敏感操作（如删除）需二次确认或权限校验。
- 所有接口强制 HTTPS。

### 4.4 前端调用规范（Vue + Axios）
- 封装 API 客户端（`api/client.ts`）：
  ```ts
  // api/users.ts
  export const fetchUsers = (params: UserQuery) => 
    client.get<User[]>('/users', { params })
  ```
- 错误统一处理（拦截器）：
  ```ts
  axios.interceptors.response.use(
    response => response,
    error => {
      if (error.response?.status === 401) router.push('/login')
      return Promise.reject(error)
    }
  )
  ```
- 加载状态管理：使用 `ref<boolean>`（如 `loading`）或 Pinia 状态。

---

> **版本**：1.0  
> **适用项目**：GORM + Vue 3 (Composition API) + PostgreSQL 全栈应用  
> **最后更新**：2026-01-21