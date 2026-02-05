---
name: api-design
description: 专业的API设计技能，涵盖RESTful API设计、GraphQL架构、认证授权、API版本控制、文档生成、性能优化、安全加固等。适用于大型项目的API架构设计。
---

# API 设计与架构技能

为2万行级别的项目提供完整的API设计和架构规范。

## RESTful API 设计原则

### 资源命名和URL设计
```typescript
// 标准的RESTful资源命名
GET    /api/v1/users              // 用户列表
POST   /api/v1/users              // 创建用户
GET    /api/v1/users/{id}         // 获取特定用户
PUT    /api/v1/users/{id}         // 更新用户
DELETE /api/v1/users/{id}         // 删除用户

// 子资源
GET    /api/v1/users/{id}/posts   // 用户的文章列表
POST   /api/v1/users/{id}/posts   // 为用户创建文章

// 动作资源 (使用POST)
POST   /api/v1/users/{id}/follow  // 关注用户
POST   /api/v1/posts/{id}/like    // 点赞文章

// 过滤和分页
GET    /api/v1/posts?author_id=1&status=published
GET    /api/v1/posts?page=2&per_page=20&sort=created_at:desc

// 搜索
GET    /api/v1/posts/search?q=keyword&category=tech

// 批量操作
POST   /api/v1/posts/batch-delete // 批量删除
PATCH  /api/v1/users/batch-update // 批量更新
```

### HTTP状态码规范
```typescript
// 成功响应 (2xx)
200 OK                    // 请求成功
201 Created              // 资源创建成功
202 Accepted             // 请求已接受，异步处理
204 No Content           // 请求成功，无返回内容

// 客户端错误 (4xx)
400 Bad Request          // 请求参数错误
401 Unauthorized         // 未认证
403 Forbidden            // 权限不足
404 Not Found            // 资源不存在
409 Conflict             // 资源冲突 (如重复创建)
422 Unprocessable Entity // 验证失败
429 Too Many Requests    // 请求频率超限

// 服务端错误 (5xx)
500 Internal Server Error // 服务器内部错误
502 Bad Gateway          // 网关错误
503 Service Unavailable  // 服务不可用
504 Gateway Timeout      // 网关超时
```

### 请求响应格式标准化
```typescript
// 统一响应格式
interface ApiResponse<T = any> {
  success: boolean
  data?: T
  message?: string
  errors?: ValidationError[]
  meta?: PaginationMeta
  timestamp: string
}

interface ValidationError {
  field: string
  message: string
  code?: string
}

interface PaginationMeta {
  page: number
  per_page: number
  total: number
  total_pages: number
  has_next: boolean
  has_prev: boolean
}

// 成功响应示例
{
  "success": true,
  "data": {
    "id": 1,
    "email": "user@example.com",
    "username": "johndoe"
  },
  "timestamp": "2024-01-15T10:30:00Z"
}

// 分页响应示例
{
  "success": true,
  "data": [...],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 150,
    "total_pages": 8,
    "has_next": true,
    "has_prev": false
  },
  "timestamp": "2024-01-15T10:30:00Z"
}

// 错误响应示例
{
  "success": false,
  "message": "Validation failed",
  "errors": [
    {
      "field": "email",
      "message": "Email is required",
      "code": "REQUIRED"
    },
    {
      "field": "password",
      "message": "Password must be at least 8 characters",
      "code": "MIN_LENGTH"
    }
  ],
  "timestamp": "2024-01-15T10:30:00Z"
}
```

## GraphQL API 设计

### Schema 设计原则
```graphql
# schema.graphql
type Query {
  # 用户查询
  users(filter: UserFilter, pagination: PaginationInput): UserConnection!
  user(id: ID!): User

  # 内容查询
  posts(filter: PostFilter, pagination: PaginationInput): PostConnection!
  post(id: ID!): Post

  # 搜索
  search(query: String!, type: SearchType): SearchResult!
}

type Mutation {
  # 用户操作
  createUser(input: CreateUserInput!): User!
  updateUser(id: ID!, input: UpdateUserInput!): User!
  deleteUser(id: ID!): Boolean!

  # 内容操作
  createPost(input: CreatePostInput!): Post!
  updatePost(id: ID!, input: UpdatePostInput!): Post!
  publishPost(id: ID!): Post!

  # 社交功能
  followUser(userId: ID!): Follow!
  unfollowUser(userId: ID!): Boolean!
  likePost(postId: ID!): Like!
}

type Subscription {
  # 实时更新
  userFollowed(userId: ID!): Follow!
  postLiked(postId: ID!): Like!
  postCreated(authorId: ID!): Post!
}

# 输入类型
input CreateUserInput {
  email: String!
  username: String!
  password: String!
  firstName: String
  lastName: String
}

input UserFilter {
  role: UserRole
  isActive: Boolean
  createdAfter: DateTime
  search: String
}

# 分页
type UserConnection {
  edges: [UserEdge!]!
  pageInfo: PageInfo!
  totalCount: Int!
}

type UserEdge {
  node: User!
  cursor: String!
}

type PageInfo {
  hasNextPage: Boolean!
  hasPreviousPage: Boolean!
  startCursor: String
  endCursor: String
}
```

### Resolver 实现模式
```typescript
// resolvers/user.ts
export const userResolvers = {
  Query: {
    users: async (
      _: any,
      { filter, pagination }: { filter?: UserFilter; pagination?: PaginationInput },
      context: GraphQLContext
    ): Promise<UserConnection> => {
      // 权限检查
      if (!context.user) {
        throw new AuthenticationError('Not authenticated')
      }

      // 构建查询
      const query = User.query()

      // 应用过滤器
      if (filter?.role) {
        query.where('role', filter.role)
      }
      if (filter?.isActive !== undefined) {
        query.where('is_active', filter.isActive)
      }
      if (filter?.createdAfter) {
        query.where('created_at', '>', filter.createdAfter)
      }
      if (filter?.search) {
        query.where(function() {
          this.where('username', 'ilike', `%${filter.search}%`)
            .orWhere('email', 'ilike', `%${filter.search}%`)
            .orWhere('first_name', 'ilike', `%${filter.search}%`)
            .orWhere('last_name', 'ilike', `%${filter.search}%`)
        })
      }

      // 应用分页
      const page = pagination?.page || 1
      const limit = Math.min(pagination?.limit || 20, 100)

      const result = await query.paginate(page, limit)

      return {
        edges: result.data.map(user => ({
          node: user,
          cursor: Buffer.from(`user:${user.id}`).toString('base64')
        })),
        pageInfo: {
          hasNextPage: result.currentPage < result.lastPage,
          hasPreviousPage: result.currentPage > 1,
          startCursor: result.data.length > 0
            ? Buffer.from(`user:${result.data[0].id}`).toString('base64')
            : null,
          endCursor: result.data.length > 0
            ? Buffer.from(`user:${result.data[result.data.length - 1].id}`).toString('base64')
            : null
        },
        totalCount: result.total
      }
    },

    user: async (_: any, { id }: { id: string }, context: GraphQLContext): Promise<User | null> => {
      if (!context.user) {
        throw new AuthenticationError('Not authenticated')
      }

      const user = await User.query().findById(id)
      if (!user) {
        throw new NotFoundError('User not found')
      }

      return user
    }
  },

  Mutation: {
    createUser: async (
      _: any,
      { input }: { input: CreateUserInput },
      context: GraphQLContext
    ): Promise<User> => {
      // 权限检查
      if (!context.user?.isAdmin) {
        throw new ForbiddenError('Insufficient permissions')
      }

      // 验证输入
      const validationResult = validateCreateUserInput(input)
      if (!validationResult.isValid) {
        throw new ValidationError('Invalid input', validationResult.errors)
      }

      // 检查重复
      const existingUser = await User.query()
        .where('email', input.email)
        .orWhere('username', input.username)
        .first()

      if (existingUser) {
        throw new ConflictError('User with this email or username already exists')
      }

      // 创建用户
      const hashedPassword = await hashPassword(input.password)
      const user = await User.query().insert({
        email: input.email,
        username: input.username,
        password: hashedPassword,
        first_name: input.firstName,
        last_name: input.lastName,
        is_active: true
      })

      return user
    }
  },

  User: {
    posts: async (user: User, args: any, context: GraphQLContext): Promise<Post[]> => {
      return await user.$relatedQuery('posts')
        .where('published_at', 'is not', null)
        .orderBy('published_at', 'desc')
    },

    followersCount: async (user: User): Promise<number> => {
      return await user.$relatedQuery('followers').count()
    },

    followingCount: async (user: User): Promise<number> => {
      return await user.$relatedQuery('following').count()
    }
  }
}
```

## 认证与授权系统

### JWT 认证架构
```typescript
// types/auth.ts
export interface JWTPayload {
  userId: number
  email: string
  username: string
  role: UserRole
  iat: number
  exp: number
}

export interface AuthTokens {
  accessToken: string
  refreshToken: string
  expiresIn: number
}

export interface LoginRequest {
  email: string
  password: string
  rememberMe?: boolean
}

export interface RegisterRequest {
  email: string
  username: string
  password: string
  firstName?: string
  lastName?: string
}

// auth/jwt.ts
export class JWTService {
  private readonly secret: string
  private readonly expiresIn: string
  private readonly refreshExpiresIn: string

  constructor() {
    this.secret = process.env.JWT_SECRET || 'default-secret'
    this.expiresIn = process.env.JWT_EXPIRES_IN || '1h'
    this.refreshExpiresIn = process.env.JWT_REFRESH_EXPIRES_IN || '7d'
  }

  generateTokens(payload: Omit<JWTPayload, 'iat' | 'exp'>): AuthTokens {
    const now = Math.floor(Date.now() / 1000)

    const accessTokenPayload: JWTPayload = {
      ...payload,
      iat: now,
      exp: now + this.getSeconds(this.expiresIn)
    }

    const refreshTokenPayload: JWTPayload = {
      ...payload,
      iat: now,
      exp: now + this.getSeconds(this.refreshExpiresIn)
    }

    return {
      accessToken: jwt.sign(accessTokenPayload, this.secret),
      refreshToken: jwt.sign(refreshTokenPayload, this.secret),
      expiresIn: this.getSeconds(this.expiresIn)
    }
  }

  verifyToken(token: string): JWTPayload {
    try {
      return jwt.verify(token, this.secret) as JWTPayload
    } catch (error) {
      throw new AuthenticationError('Invalid token')
    }
  }

  private getSeconds(timeString: string): number {
    const match = timeString.match(/^(\d+)([smhd])$/)
    if (!match) return 3600 // 默认1小时

    const value = parseInt(match[1])
    const unit = match[2]

    switch (unit) {
      case 's': return value
      case 'm': return value * 60
      case 'h': return value * 3600
      case 'd': return value * 86400
      default: return 3600
    }
  }
}
```

### RBAC 权限系统
```typescript
// types/permissions.ts
export enum Permission {
  // 用户权限
  USER_READ = 'user:read',
  USER_CREATE = 'user:create',
  USER_UPDATE = 'user:update',
  USER_DELETE = 'user:delete',

  // 文章权限
  POST_READ = 'post:read',
  POST_CREATE = 'post:create',
  POST_UPDATE = 'post:update',
  POST_PUBLISH = 'post:publish',
  POST_DELETE = 'post:delete',

  // 评论权限
  COMMENT_READ = 'comment:read',
  COMMENT_CREATE = 'comment:create',
  COMMENT_UPDATE = 'comment:update',
  COMMENT_DELETE = 'comment:delete',

  // 管理权限
  ADMIN_USER_MANAGE = 'admin:user:manage',
  ADMIN_CONTENT_MANAGE = 'admin:content:manage',
  ADMIN_SYSTEM_CONFIG = 'admin:system:config'
}

export enum Role {
  GUEST = 'guest',
  USER = 'user',
  MODERATOR = 'moderator',
  ADMIN = 'admin'
}

// 角色权限映射
export const ROLE_PERMISSIONS: Record<Role, Permission[]> = {
  [Role.GUEST]: [
    Permission.POST_READ,
    Permission.COMMENT_READ
  ],
  [Role.USER]: [
    Permission.USER_READ,
    Permission.USER_UPDATE,
    Permission.POST_READ,
    Permission.POST_CREATE,
    Permission.POST_UPDATE,
    Permission.COMMENT_READ,
    Permission.COMMENT_CREATE,
    Permission.COMMENT_UPDATE
  ],
  [Role.MODERATOR]: [
    ...ROLE_PERMISSIONS[Role.USER],
    Permission.POST_PUBLISH,
    Permission.COMMENT_DELETE
  ],
  [Role.ADMIN]: [
    ...Object.values(Permission)
  ]
}

// permissions/rbac.ts
export class RBACService {
  hasPermission(user: User, permission: Permission): boolean {
    const userPermissions = ROLE_PERMISSIONS[user.role] || []
    return userPermissions.includes(permission)
  }

  hasAnyPermission(user: User, permissions: Permission[]): boolean {
    return permissions.some(permission => this.hasPermission(user, permission))
  }

  hasAllPermissions(user: User, permissions: Permission[]): boolean {
    return permissions.every(permission => this.hasPermission(user, permission))
  }

  canAccessResource(user: User, resource: string, action: string): boolean {
    const permission = `${resource}:${action}` as Permission
    return this.hasPermission(user, permission)
  }

  filterAccessibleResources<T extends { ownerId?: number; isPublic?: boolean }>(
    user: User,
    resources: T[],
    action: string
  ): T[] {
    return resources.filter(resource => {
      // 公开资源
      if (resource.isPublic) return true

      // 自己的资源
      if (resource.ownerId === user.id) return true

      // 检查权限
      return this.canAccessResource(user, 'resource', action)
    })
  }
}
```

### OAuth 2.0 集成
```typescript
// auth/oauth.ts
export class OAuthService {
  private readonly providers = new Map<string, OAuthProvider>()

  constructor() {
    this.setupProviders()
  }

  private setupProviders() {
    // GitHub OAuth
    this.providers.set('github', {
      authorizationURL: 'https://github.com/login/oauth/authorize',
      tokenURL: 'https://github.com/login/oauth/access_token',
      clientId: process.env.GITHUB_CLIENT_ID!,
      clientSecret: process.env.GITHUB_CLIENT_SECRET!,
      scope: ['user:email', 'read:user']
    })

    // Google OAuth
    this.providers.set('google', {
      authorizationURL: 'https://accounts.google.com/o/oauth2/v2/auth',
      tokenURL: 'https://oauth2.googleapis.com/token',
      clientId: process.env.GOOGLE_CLIENT_ID!,
      clientSecret: process.env.GOOGLE_CLIENT_SECRET!,
      scope: ['openid', 'email', 'profile']
    })
  }

  getAuthorizationURL(provider: string, state: string): string {
    const config = this.providers.get(provider)
    if (!config) throw new Error(`Unsupported provider: ${provider}`)

    const params = new URLSearchParams({
      client_id: config.clientId,
      redirect_uri: `${process.env.BASE_URL}/auth/${provider}/callback`,
      scope: config.scope.join(' '),
      state,
      response_type: 'code'
    })

    return `${config.authorizationURL}?${params}`
  }

  async exchangeCodeForToken(provider: string, code: string): Promise<OAuthToken> {
    const config = this.providers.get(provider)
    if (!config) throw new Error(`Unsupported provider: ${provider}`)

    const response = await fetch(config.tokenURL, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/x-www-form-urlencoded',
        'Accept': 'application/json'
      },
      body: new URLSearchParams({
        client_id: config.clientId,
        client_secret: config.clientSecret,
        code,
        grant_type: 'authorization_code',
        redirect_uri: `${process.env.BASE_URL}/auth/${provider}/callback`
      })
    })

    if (!response.ok) {
      throw new Error(`OAuth token exchange failed: ${response.statusText}`)
    }

    return await response.json()
  }

  async getUserInfo(provider: string, token: OAuthToken): Promise<OAuthUserInfo> {
    const config = this.providers.get(provider)
    if (!config) throw new Error(`Unsupported provider: ${provider}`)

    // 根据不同提供商获取用户信息
    switch (provider) {
      case 'github':
        return await this.getGitHubUserInfo(token)
      case 'google':
        return await this.getGoogleUserInfo(token)
      default:
        throw new Error(`Unsupported provider: ${provider}`)
    }
  }
}
```

## API 版本控制和兼容性

### 版本控制策略
```typescript
// 版本控制中间件
export class VersioningMiddleware {
  private readonly supportedVersions = ['v1', 'v2']
  private readonly defaultVersion = 'v1'

  handle(req: Request, res: Response, next: NextFunction) {
    // 从Accept头获取版本
    const acceptHeader = req.headers['accept'] || ''
    const versionMatch = acceptHeader.match(/application\/vnd\.api\.([^+]+)/)

    if (versionMatch && this.supportedVersions.includes(versionMatch[1])) {
      req.apiVersion = versionMatch[1]
    } else {
      req.apiVersion = this.defaultVersion
    }

    // 设置响应头
    res.setHeader('X-API-Version', req.apiVersion)
    next()
  }
}

// 版本路由
app.use('/api', versioningMiddleware)

// v1 路由
app.use('/api/v1', v1Routes)

// v2 路由
app.use('/api/v2', v2Routes)

// 默认重定向到最新版本
app.get('/api', (req, res) => {
  res.redirect(`/api/${latestVersion}`)
})
```

### API 演进策略
```typescript
// API 演进工具
export class APIEvolutionManager {
  private readonly breakingChanges = new Map<string, BreakingChange[]>()

  constructor() {
    this.loadBreakingChanges()
  }

  // 记录破坏性变更
  recordBreakingChange(version: string, change: BreakingChange) {
    if (!this.breakingChanges.has(version)) {
      this.breakingChanges.set(version, [])
    }
    this.breakingChanges.get(version)!.push(change)
  }

  // 检查兼容性
  checkCompatibility(fromVersion: string, toVersion: string): CompatibilityReport {
    const fromChanges = this.breakingChanges.get(fromVersion) || []
    const toChanges = this.breakingChanges.get(toVersion) || []

    const breakingChanges = toChanges.filter(change =>
      change.introducedVersion > fromVersion
    )

    return {
      isCompatible: breakingChanges.length === 0,
      breakingChanges,
      migrationGuide: this.generateMigrationGuide(breakingChanges)
    }
  }

  private generateMigrationGuide(changes: BreakingChange[]): string {
    return changes.map(change =>
      `- ${change.description}\n  Migration: ${change.migrationGuide}`
    ).join('\n')
  }
}

interface BreakingChange {
  id: string
  description: string
  introducedVersion: string
  affectedEndpoints: string[]
  migrationGuide: string
  severity: 'low' | 'medium' | 'high'
}
```

## API 文档和测试

### OpenAPI/Swagger 文档
```yaml
# openapi.yaml
openapi: 3.0.3
info:
  title: My API
  version: 1.0.0
  description: RESTful API for the application

servers:
  - url: https://api.example.com/v1
    description: Production server
  - url: http://localhost:3000/v1
    description: Development server

components:
  securitySchemes:
    bearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT

  schemas:
    User:
      type: object
      properties:
        id:
          type: integer
          format: int64
        email:
          type: string
          format: email
        username:
          type: string
          minLength: 3
          maxLength: 50
        firstName:
          type: string
        lastName:
          type: string
        role:
          type: string
          enum: [user, admin, moderator]
        isActive:
          type: boolean
        createdAt:
          type: string
          format: date-time
        updatedAt:
          type: string
          format: date-time
      required:
        - id
        - email
        - username
        - role
        - isActive

    Error:
      type: object
      properties:
        success:
          type: boolean
          example: false
        message:
          type: string
        errors:
          type: array
          items:
            type: object
            properties:
              field:
                type: string
              message:
                type: string
              code:
                type: string
        timestamp:
          type: string
          format: date-time

paths:
  /users:
    get:
      summary: Get users list
      security:
        - bearerAuth: []
      parameters:
        - name: page
          in: query
          schema:
            type: integer
            minimum: 1
            default: 1
        - name: per_page
          in: query
          schema:
            type: integer
            minimum: 1
            maximum: 100
            default: 20
        - name: search
          in: query
          schema:
            type: string
      responses:
        '200':
          description: Successful response
          content:
            application/json:
              schema:
                type: object
                properties:
                  success:
                    type: boolean
                    example: true
                  data:
                    type: array
                    items:
                      $ref: '#/components/schemas/User'
                  meta:
                    $ref: '#/components/schemas/PaginationMeta'
                  timestamp:
                    type: string
                    format: date-time
        '401':
          description: Unauthorized
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Error'
```

### API 测试策略
```typescript
// tests/api/users.test.ts
import { describe, it, expect, beforeAll, afterAll } from '@jest/globals'
import request from 'supertest'
import { app } from '../../src/app'
import { createTestUser, cleanupTestData } from '../helpers'

describe('Users API', () => {
  let authToken: string
  let testUser: any

  beforeAll(async () => {
    // 创建测试用户和获取token
    const result = await createTestUser()
    authToken = result.token
    testUser = result.user
  })

  afterAll(async () => {
    // 清理测试数据
    await cleanupTestData()
  })

  describe('GET /api/v1/users', () => {
    it('should return users list', async () => {
      const response = await request(app)
        .get('/api/v1/users')
        .set('Authorization', `Bearer ${authToken}`)
        .expect(200)

      expect(response.body.success).toBe(true)
      expect(Array.isArray(response.body.data)).toBe(true)
      expect(response.body.data.length).toBeGreaterThan(0)
      expect(response.body).toHaveProperty('meta')
    })

    it('should support pagination', async () => {
      const response = await request(app)
        .get('/api/v1/users?page=1&per_page=5')
        .set('Authorization', `Bearer ${authToken}`)
        .expect(200)

      expect(response.body.meta.page).toBe(1)
      expect(response.body.meta.per_page).toBe(5)
      expect(response.body.data.length).toBeLessThanOrEqual(5)
    })

    it('should support search', async () => {
      const response = await request(app)
        .get('/api/v1/users?search=test')
        .set('Authorization', `Bearer ${authToken}`)
        .expect(200)

      expect(response.body.success).toBe(true)
      // 验证搜索结果
    })

    it('should require authentication', async () => {
      await request(app)
        .get('/api/v1/users')
        .expect(401)
    })
  })

  describe('GET /api/v1/users/:id', () => {
    it('should return user details', async () => {
      const response = await request(app)
        .get(`/api/v1/users/${testUser.id}`)
        .set('Authorization', `Bearer ${authToken}`)
        .expect(200)

      expect(response.body.success).toBe(true)
      expect(response.body.data.id).toBe(testUser.id)
      expect(response.body.data.email).toBe(testUser.email)
    })

    it('should return 404 for non-existent user', async () => {
      await request(app)
        .get('/api/v1/users/99999')
        .set('Authorization', `Bearer ${authToken}`)
        .expect(404)
    })
  })

  describe('POST /api/v1/users', () => {
    it('should create new user', async () => {
      const userData = {
        email: 'newuser@example.com',
        username: 'newuser',
        password: 'password123',
        firstName: 'New',
        lastName: 'User'
      }

      const response = await request(app)
        .post('/api/v1/users')
        .set('Authorization', `Bearer ${authToken}`)
        .send(userData)
        .expect(201)

      expect(response.body.success).toBe(true)
      expect(response.body.data.email).toBe(userData.email)
      expect(response.body.data.username).toBe(userData.username)
    })

    it('should validate input data', async () => {
      const invalidData = {
        email: 'invalid-email',
        username: '',
        password: '123'
      }

      const response = await request(app)
        .post('/api/v1/users')
        .set('Authorization', `Bearer ${authToken}`)
        .send(invalidData)
        .expect(422)

      expect(response.body.success).toBe(false)
      expect(Array.isArray(response.body.errors)).toBe(true)
    })
  })
})
```

### GraphQL 测试
```typescript
// tests/graphql/user.test.ts
import { describe, it, expect, beforeAll } from '@jest/globals'
import { graphql } from 'graphql'
import { schema } from '../../src/graphql/schema'
import { createTestContext } from '../helpers'

describe('User GraphQL', () => {
  let context: any

  beforeAll(async () => {
    context = await createTestContext()
  })

  describe('Query.users', () => {
    it('should return users list', async () => {
      const query = `
        query GetUsers($filter: UserFilter, $pagination: PaginationInput) {
          users(filter: $filter, pagination: $pagination) {
            edges {
              node {
                id
                email
                username
                firstName
                lastName
                role
                isActive
              }
              cursor
            }
            pageInfo {
              hasNextPage
              hasPreviousPage
              startCursor
              endCursor
            }
            totalCount
          }
        }
      `

      const variables = {
        pagination: {
          page: 1,
          limit: 10
        }
      }

      const result = await graphql({
        schema,
        source: query,
        variableValues: variables,
        contextValue: context
      })

      expect(result.errors).toBeUndefined()
      expect(result.data?.users.edges).toBeDefined()
      expect(result.data?.users.totalCount).toBeGreaterThanOrEqual(0)
    })

    it('should support filtering', async () => {
      const query = `
        query GetFilteredUsers {
          users(filter: { isActive: true }) {
            edges {
              node {
                isActive
              }
            }
          }
        }
      `

      const result = await graphql({
        schema,
        source: query,
        contextValue: context
      })

      expect(result.errors).toBeUndefined()
      result.data?.users.edges.forEach((edge: any) => {
        expect(edge.node.isActive).toBe(true)
      })
    })
  })

  describe('Mutation.createUser', () => {
    it('should create new user', async () => {
      const mutation = `
        mutation CreateUser($input: CreateUserInput!) {
          createUser(input: $input) {
            id
            email
            username
            firstName
            lastName
            role
            isActive
          }
        }
      `

      const variables = {
        input: {
          email: 'test@example.com',
          username: 'testuser',
          password: 'password123',
          firstName: 'Test',
          lastName: 'User'
        }
      }

      const result = await graphql({
        schema,
        source: mutation,
        variableValues: variables,
        contextValue: context
      })

      expect(result.errors).toBeUndefined()
      expect(result.data?.createUser.id).toBeDefined()
      expect(result.data?.createUser.email).toBe(variables.input.email)
    })
  })
})
```

这个API设计技能提供了完整的API架构规范，涵盖了从RESTful设计到GraphQL实现、认证授权、版本控制、文档和测试的各个方面。需要配合具体的技术栈实现来使用。