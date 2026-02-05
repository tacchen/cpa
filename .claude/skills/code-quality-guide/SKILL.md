---
name: code-quality-guide
description: 代码质量检查指南，确保生成的代码逻辑清晰、架构合理、安全可靠、高性能且易维护。提供代码审查清单、质量标准和最佳实践。
---

# 代码质量检查指南

确保AI生成代码的质量、正确性和可维护性。本指南为所有技能提供统一的代码质量标准。

## 🔍 代码生成质量标准

### 必须满足的核心要求

#### ✅ 1. 功能完整性检查
```typescript
// ❌ 错误的例子 - 缺少错误处理
async function createUser(data) {
  return await db.users.create(data)
}

// ✅ 正确的例子 - 完整的错误处理和验证
async function createUser(userData: CreateUserRequest): Promise<User> {
  // 输入验证
  const validation = validateCreateUserInput(userData)
  if (!validation.isValid) {
    throw new ValidationError('Invalid user data', validation.errors)
  }

  // 检查重复
  const existing = await userRepo.findByEmail(userData.email)
  if (existing) {
    throw new ConflictError('User with this email already exists')
  }

  // 密码加密
  const hashedPassword = await hashPassword(userData.password)

  // 创建用户
  const user = await userRepo.create({
    ...userData,
    password: hashedPassword
  })

  // 发送欢迎邮件（异步）
  setImmediate(() => sendWelcomeEmail(user.email))

  return user
}
```

#### ✅ 2. 架构清晰性检查
```typescript
// ❌ 错误的例子 - 所有逻辑混在一起
app.post('/users', async (req, res) => {
  const user = await db.users.create(req.body)
  await sendEmail(user.email, 'Welcome!')
  res.json(user)
})

// ✅ 正确的例子 - 分层架构，职责分离
// routes/userRoutes.ts
router.post('/users', userController.createUser)

// controllers/userController.ts
async createUser(req: Request, res: Response) {
  try {
    const user = await userService.createUser(req.body)
    await notificationService.sendWelcomeEmail(user.email)

    res.status(201).json({
      success: true,
      data: userResponseSerializer(user)
    })
  } catch (error) {
    handleControllerError(error, res)
  }
}

// services/userService.ts
async createUser(userData: CreateUserRequest): Promise<User> {
  // 业务逻辑实现
}
```

#### ✅ 3. 安全合规性检查
```typescript
// ❌ 危险的代码 - SQL注入风险
app.get('/users/:id', (req, res) => {
  db.query(`SELECT * FROM users WHERE id = ${req.params.id}`)
})

// ✅ 安全的代码 - 参数化查询
app.get('/users/:id', async (req, res) => {
  const userId = parseInt(req.params.id)
  if (isNaN(userId)) {
    return res.status(400).json({ error: 'Invalid user ID' })
  }

  const user = await userRepo.findById(userId)
  if (!user) {
    return res.status(404).json({ error: 'User not found' })
  }

  res.json(user)
})
```

#### ✅ 4. 性能优化检查
```typescript
// ❌ 性能问题 - N+1查询
app.get('/posts', async (req, res) => {
  const posts = await postRepo.findAll()
  for (const post of posts) {
    post.author = await userRepo.findById(post.authorId)
    post.comments = await commentRepo.findByPostId(post.id)
  }
  res.json(posts)
})

// ✅ 优化的代码 - 预加载关联数据
app.get('/posts', async (req, res) => {
  const posts = await postRepo.findAllWithRelations({
    include: ['author', 'comments.author'],
    limit: 20,
    offset: parseInt(req.query.offset) || 0
  })
  res.json(posts)
})
```

#### ✅ 5. 错误处理完整性检查
```typescript
// ❌ 不完整的错误处理
try {
  await riskyOperation()
} catch (error) {
  console.log(error)
  res.status(500).json({ error: 'Something went wrong' })
}

// ✅ 完整的错误处理
try {
  await riskyOperation()
} catch (error) {
  logger.error('Operation failed', {
    error: error.message,
    stack: error.stack,
    userId: req.user?.id,
    operation: 'riskyOperation'
  })

  if (error instanceof ValidationError) {
    return res.status(400).json({
      success: false,
      message: 'Validation failed',
      errors: error.details
    })
  }

  if (error instanceof AuthorizationError) {
    return res.status(403).json({
      success: false,
      message: 'Access denied'
    })
  }

  // 未知错误
  res.status(500).json({
    success: false,
    message: 'Internal server error',
    requestId: req.requestId
  })
}
```

## 🛠️ 依赖管理最佳实践

### 版本锁定和兼容性
```json
// package.json - 前端依赖管理
{
  "name": "my-app",
  "version": "1.0.0",
  "dependencies": {
    "vue": "^3.3.0",           // 兼容版本范围
    "axios": "^1.5.0",
    "@types/node": "^20.8.0"   // 精确版本
  },
  "devDependencies": {
    "@vue/eslint-config-typescript": "^12.0.0",
    "vitest": "^0.34.0"
  },
  "engines": {
    "node": ">=18.0.0",        // Node.js版本要求
    "npm": ">=9.0.0"
  }
}
```

```go
// go.mod - Go依赖管理
module github.com/myorg/myapp

go 1.21

require (
    github.com/gin-gonic/gin v1.9.1
    github.com/golang-jwt/jwt/v5 v5.0.0
    gorm.io/gorm v1.25.2
    gorm.io/driver/postgres v1.5.2
)

// 替换为内部依赖（如果需要）
replace github.com/myorg/internal => ../internal

// 排除有问题的版本
exclude github.com/problematic/package v1.0.0
```

### 安全依赖检查
```bash
# 检查已知的安全漏洞
npm audit
go mod why -m github.com/vulnerable/package

# 使用安全扫描工具
# 前端
npm run security-scan

# 后端
gosec ./...
trivy fs --security-checks vuln .

# 容器镜像扫描
trivy image myapp:latest
```

## 🔒 安全审查清单

### 认证与授权
- [ ] 使用强密码策略（最小长度、复杂度要求）
- [ ] 密码安全存储（bcrypt/scrypt，盐值处理）
- [ ] JWT token有合理的过期时间
- [ ] 敏感操作需要双因素认证
- [ ] 正确的CORS配置
- [ ] Rate limiting防止暴力攻击

### 数据保护
- [ ] 输入数据验证和清理
- [ ] SQL注入防护（参数化查询）
- [ ] XSS防护（前端数据转义）
- [ ] CSRF防护
- [ ] 敏感数据加密存储
- [ ] HTTPS强制使用
- [ ] 安全的会话管理

### API安全
- [ ] 适当的HTTP方法限制
- [ ] 请求大小限制
- [ ] 文件上传安全检查
- [ ] API密钥安全存储
- [ ] 审计日志记录
- [ ] 错误信息不泄露敏感信息

### 代码安全
```typescript
// ✅ 安全的文件上传
const multer = require('multer')
const upload = multer({
  limits: { fileSize: 5 * 1024 * 1024 }, // 5MB限制
  fileFilter: (req, file, cb) => {
    // 只允许特定类型的文件
    const allowedTypes = ['image/jpeg', 'image/png', 'image/gif']
    if (allowedTypes.includes(file.mimetype)) {
      cb(null, true)
    } else {
      cb(new Error('Invalid file type'))
    }
  }
})

// ✅ 安全的数据库查询
const user = await db.users.findOne({
  where: {
    id: req.params.id,  // 自动转义
    active: true
  }
})
```

## 🧪 测试覆盖要求

### 单元测试标准
```typescript
// 业务逻辑单元测试
describe('UserService', () => {
  let userService: UserService
  let mockUserRepo: jest.Mocked<UserRepository>

  beforeEach(() => {
    mockUserRepo = {
      findById: jest.fn(),
      findByEmail: jest.fn(),
      create: jest.fn(),
      update: jest.fn()
    }
    userService = new UserService(mockUserRepo)
  })

  describe('createUser', () => {
    it('should create user successfully', async () => {
      const userData = {
        email: 'test@example.com',
        username: 'testuser',
        password: 'password123'
      }

      mockUserRepo.findByEmail.mockResolvedValue(null)
      mockUserRepo.create.mockResolvedValue({
        id: 1,
        ...userData,
        password: 'hashed_password'
      })

      const result = await userService.createUser(userData)

      expect(result.id).toBe(1)
      expect(result.email).toBe(userData.email)
      expect(mockUserRepo.create).toHaveBeenCalledWith(
        expect.objectContaining({
          email: userData.email,
          username: userData.username,
          password: expect.stringMatching(/^hashed_/)
        })
      )
    })

    it('should throw error for duplicate email', async () => {
      mockUserRepo.findByEmail.mockResolvedValue({ id: 1, email: 'test@example.com' })

      await expect(userService.createUser({
        email: 'test@example.com',
        username: 'testuser',
        password: 'password123'
      })).rejects.toThrow(ConflictError)
    })
  })
})
```

### 集成测试标准
```typescript
// API集成测试
describe('User API', () => {
  let app: Express
  let db: Database

  beforeAll(async () => {
    // 设置测试数据库
    db = await createTestDatabase()
    app = createApp(db)
  })

  afterAll(async () => {
    await db.close()
  })

  beforeEach(async () => {
    // 清理测试数据
    await db.clean()
  })

  describe('POST /api/v1/users', () => {
    it('should create user and return 201', async () => {
      const userData = {
        email: 'john@example.com',
        username: 'johndoe',
        password: 'SecurePass123!'
      }

      const response = await request(app)
        .post('/api/v1/users')
        .send(userData)
        .expect(201)

      expect(response.body.success).toBe(true)
      expect(response.body.data).toHaveProperty('id')
      expect(response.body.data.email).toBe(userData.email)

      // 验证数据库中确实创建了用户
      const userInDb = await db.users.findByEmail(userData.email)
      expect(userInDb).toBeTruthy()
      expect(userInDb.password).not.toBe(userData.password) // 密码应该被哈希
    })

    it('should return 400 for invalid data', async () => {
      const invalidData = {
        email: 'invalid-email',
        username: '',
        password: '123'
      }

      const response = await request(app)
        .post('/api/v1/users')
        .send(invalidData)
        .expect(400)

      expect(response.body.success).toBe(false)
      expect(response.body.errors).toBeDefined()
      expect(response.body.errors.length).toBeGreaterThan(0)
    })
  })
})
```

### E2E测试标准
```typescript
// 前端E2E测试
describe('User Registration Flow', () => {
  it('should allow user to register successfully', () => {
    // 访问注册页面
    cy.visit('/register')

    // 填写表单
    cy.get('[data-cy=email]').type('newuser@example.com')
    cy.get('[data-cy=username]').type('newuser')
    cy.get('[data-cy=password]').type('SecurePass123!')
    cy.get('[data-cy=confirm-password]').type('SecurePass123!')

    // 提交表单
    cy.get('[data-cy=submit]').click()

    // 验证成功重定向
    cy.url().should('include', '/dashboard')

    // 验证用户信息显示
    cy.get('[data-cy=user-email]').should('contain', 'newuser@example.com')
  })

  it('should show validation errors for invalid input', () => {
    cy.visit('/register')

    // 填写无效数据
    cy.get('[data-cy=email]').type('invalid-email')
    cy.get('[data-cy=username]').type('u')
    cy.get('[data-cy=password]').type('123')
    cy.get('[data-cy=submit]').click()

    // 验证错误信息显示
    cy.get('[data-cy=email-error]').should('be.visible')
    cy.get('[data-cy=username-error]').should('be.visible')
    cy.get('[data-cy=password-error]').should('be.visible')

    // 验证没有重定向
    cy.url().should('include', '/register')
  })
})
```

## 📊 性能优化检查点

### 数据库性能
- [ ] 查询使用适当的索引
- [ ] 避免SELECT *，只选择需要的字段
- [ ] 使用分页限制结果数量
- [ ] 复杂查询使用EXPLAIN分析
- [ ] 定期清理无用索引
- [ ] 监控慢查询日志

### 前端性能
- [ ] 组件懒加载
- [ ] 图片优化和懒加载
- [ ] 代码分割
- [ ] Bundle大小控制
- [ ] 缓存策略
- [ ] 虚拟滚动大数据列表

### API性能
- [ ] 响应压缩
- [ ] 适当的缓存头
- [ ] 数据库连接池
- [ ] 请求合并（GraphQL）
- [ ] CDN使用
- [ ] 限流和熔断

## 🔧 代码审查清单

### 通用检查项
- [ ] 代码符合项目编码规范
- [ ] 函数/方法职责单一
- [ ] 变量和函数命名清晰
- [ ] 注释准确且必要
- [ ] 没有遗留的调试代码
- [ ] 错误处理完整
- [ ] 日志记录适当

### 架构检查项
- [ ] 分层架构清晰
- [ ] 依赖关系正确
- [ ] 接口定义合理
- [ ] 配置管理得当
- [ ] 扩展性考虑充分

### 安全检查项
- [ ] 输入验证完整
- [ ] 敏感数据处理安全
- [ ] 认证授权正确
- [ ] HTTPS强制使用
- [ ] 安全头设置正确

### 测试检查项
- [ ] 单元测试覆盖核心逻辑
- [ ] 集成测试验证接口
- [ ] E2E测试覆盖关键流程
- [ ] 错误场景测试完整
- [ ] 测试代码质量良好

### 性能检查项
- [ ] 查询优化
- [ ] 缓存使用合理
- [ ] 资源使用高效
- [ ] 响应时间合理
- [ ] 内存泄漏检查

## 🚀 部署就绪检查

### 环境配置
```bash
# 环境变量检查脚本
#!/bin/bash

required_vars=(
  "DATABASE_URL"
  "JWT_SECRET"
  "REDIS_URL"
  "AWS_ACCESS_KEY_ID"
  "AWS_SECRET_ACCESS_KEY"
)

missing_vars=()

for var in "${required_vars[@]}"; do
  if [[ -z "${!var}" ]]; then
    missing_vars+=("$var")
  fi
done

if [[ ${#missing_vars[@]} -gt 0 ]]; then
  echo "Missing required environment variables:"
  printf '%s\n' "${missing_vars[@]}"
  exit 1
fi

echo "All required environment variables are set"
```

### 健康检查端点
```typescript
// 应用健康检查
app.get('/health', (req, res) => {
  res.json({
    status: 'healthy',
    timestamp: new Date().toISOString(),
    uptime: process.uptime(),
    version: process.env.npm_package_version
  })
})

// 数据库健康检查
app.get('/health/db', async (req, res) => {
  try {
    await db.authenticate()
    res.json({ status: 'healthy', database: 'connected' })
  } catch (error) {
    res.status(503).json({ status: 'unhealthy', database: 'disconnected' })
  }
})

// 依赖服务健康检查
app.get('/health/ready', async (req, res) => {
  const checks = await Promise.allSettled([
    checkDatabase(),
    checkRedis(),
    checkExternalAPI()
  ])

  const failed = checks.filter(check => check.status === 'rejected')

  if (failed.length > 0) {
    res.status(503).json({
      status: 'not ready',
      failed: failed.map(f => f.reason)
    })
  } else {
    res.json({ status: 'ready' })
  }
})
```

### 监控告警配置
```typescript
// 应用指标收集
import { collectDefaultMetrics, register, Gauge, Counter } from 'prom-client'

// 自定义指标
const activeUsers = new Gauge({
  name: 'active_users_total',
  help: 'Number of active users'
})

const apiRequests = new Counter({
  name: 'api_requests_total',
  help: 'Total number of API requests',
  labelNames: ['method', 'endpoint', 'status']
})

// 指标端点
app.get('/metrics', async (req, res) => {
  res.set('Content-Type', register.contentType)
  res.end(await register.metrics())
})

// 业务指标更新
app.use((req, res, next) => {
  const start = Date.now()

  res.on('finish', () => {
    const duration = Date.now() - start
    apiRequests.inc({
      method: req.method,
      endpoint: req.route?.path || req.path,
      status: res.statusCode.toString()
    })
  })

  next()
})
```

## 📈 持续改进机制

### 代码质量指标监控
- 单元测试覆盖率 > 80%
- 集成测试通过率 = 100%
- 性能基准测试通过
- 安全扫描无高危漏洞
- 代码重复率 < 5%

### 定期审查和更新
- 每月进行一次全面代码审查
- 每季度更新依赖包
- 每半年进行安全审计
- 持续监控性能指标
- 根据用户反馈优化功能

这个代码质量指南确保了所有生成的代码都能达到生产级别的质量标准。通过严格的质量检查和最佳实践，我们可以保证代码的正确性、可维护性和安全性。