---
name: architecture-deployment
description: 专业的项目架构和部署技能，涵盖微服务架构设计、DevOps实践、CI/CD流水线、容器化部署、云原生技术、监控告警、性能优化等。适用于大型项目的架构设计和运维部署。
---

# 项目架构与部署技能

为2万行级别的项目提供完整的架构设计和部署规范。

## 微服务架构设计

### 服务拆分策略
```typescript
// 服务边界定义
interface ServiceBoundaries {
  // 用户服务
  userService: {
    responsibilities: [
      '用户注册登录',
      '用户资料管理',
      '权限控制',
      '用户认证'
    ],
    entities: ['User', 'Role', 'Permission', 'Session'],
    dependencies: []
  },

  // 内容服务
  contentService: {
    responsibilities: [
      '文章管理',
      '评论系统',
      '标签分类',
      '内容审核'
    ],
    entities: ['Post', 'Comment', 'Tag', 'Category'],
    dependencies: ['userService']
  },

  // 通知服务
  notificationService: {
    responsibilities: [
      '邮件发送',
      '推送通知',
      '短信服务',
      '通知模板'
    ],
    entities: ['Notification', 'Template', 'Message'],
    dependencies: ['userService']
  },

  // 搜索服务
  searchService: {
    responsibilities: [
      '全文搜索',
      '索引管理',
      '搜索建议',
      '过滤排序'
    ],
    entities: ['SearchIndex', 'SearchResult'],
    dependencies: ['contentService']
  },

  // 文件服务
  fileService: {
    responsibilities: [
      '文件上传',
      '文件存储',
      '图片处理',
      'CDN分发'
    ],
    entities: ['File', 'Image', 'Document'],
    dependencies: []
  }
}

// 领域驱动设计 (DDD) 结构
interface DomainArchitecture {
  domain: {
    entities: string[]        // 实体
    valueObjects: string[]    // 值对象
    aggregates: string[]      // 聚合根
    domainServices: string[]  // 领域服务
    domainEvents: string[]    // 领域事件
  },
  application: {
    commands: string[]        // 命令
    queries: string[]         // 查询
    handlers: string[]        // 处理器
    dtos: string[]           // 数据传输对象
  },
  infrastructure: {
    repositories: string[]    // 仓储实现
    externalServices: string[] // 外部服务
    configurations: string[]   // 配置
  },
  presentation: {
    controllers: string[]     // 控制器
    middlewares: string[]     // 中间件
    views: string[]          // 视图
  }
}
```

### API Gateway 设计
```typescript
// API Gateway 配置
interface APIGatewayConfig {
  routes: GatewayRoute[]
  middlewares: GatewayMiddleware[]
  rateLimits: RateLimitConfig[]
  circuitBreakers: CircuitBreakerConfig[]
}

interface GatewayRoute {
  path: string
  method: string
  service: string
  stripPrefix: boolean
  retries: number
  timeout: number
  middlewares: string[]
}

interface GatewayMiddleware {
  name: string
  type: 'auth' | 'cors' | 'rate-limit' | 'logging' | 'tracing'
  config: Record<string, any>
}

// Kong Gateway 配置示例
const kongConfig: APIGatewayConfig = {
  routes: [
    {
      path: '/api/v1/users',
      method: '*',
      service: 'user-service',
      stripPrefix: false,
      retries: 3,
      timeout: 30000,
      middlewares: ['auth', 'rate-limit', 'logging']
    },
    {
      path: '/api/v1/posts',
      method: '*',
      service: 'content-service',
      stripPrefix: false,
      retries: 3,
      timeout: 30000,
      middlewares: ['auth', 'cors', 'logging']
    }
  ],
  middlewares: [
    {
      name: 'auth',
      type: 'auth',
      config: {
        keycloakUrl: 'https://auth.example.com',
        realm: 'myapp',
        clientId: 'api-gateway'
      }
    },
    {
      name: 'rate-limit',
      type: 'rate-limit',
      config: {
        limit: 100,
        window: 60, // 每分钟100次
        strategy: 'sliding-window'
      }
    }
  ]
}
```

### 服务间通信
```typescript
// 同步通信 - HTTP/gRPC
interface SyncCommunication {
  // REST API 客户端
  restClient: {
    baseUrl: string
    timeout: number
    retries: number
    circuitBreaker: CircuitBreakerConfig
  },

  // gRPC 客户端
  grpcClient: {
    address: string
    credentials: GRPCCredentials
    interceptors: GRPCInterceptor[]
  }
}

// 异步通信 - 消息队列
interface AsyncCommunication {
  // 事件驱动架构
  eventBus: {
    provider: 'kafka' | 'rabbitmq' | 'nats'
    topics: EventTopic[]
    consumers: EventConsumer[]
  },

  // 消息格式
  messageFormat: {
    contentType: 'json' | 'protobuf' | 'avro'
    schemaRegistry: string
    versioning: 'semantic' | 'timestamp'
  }
}

// 事件定义
interface EventTopic {
  name: string
  partitions: number
  retention: string
  schema: EventSchema
}

interface EventSchema {
  eventType: string
  version: string
  fields: EventField[]
}

interface EventField {
  name: string
  type: 'string' | 'number' | 'boolean' | 'object' | 'array'
  required: boolean
  description: string
}

// Saga 模式 - 分布式事务
class SagaOrchestrator {
  private steps: SagaStep[] = []
  private compensations: Map<string, CompensationAction> = new Map()

  addStep(step: SagaStep) {
    this.steps.push(step)
    if (step.compensation) {
      this.compensations.set(step.id, step.compensation)
    }
  }

  async execute(context: SagaContext): Promise<SagaResult> {
    const executedSteps: string[] = []

    try {
      for (const step of this.steps) {
        await step.execute(context)
        executedSteps.push(step.id)
      }

      return { success: true }
    } catch (error) {
      // 补偿操作
      for (const stepId of executedSteps.reverse()) {
        const compensation = this.compensations.get(stepId)
        if (compensation) {
          try {
            await compensation.execute(context)
          } catch (compError) {
            // 记录补偿失败，但继续其他补偿
            console.error(`Compensation failed for step ${stepId}:`, compError)
          }
        }
      }

      return { success: false, error }
    }
  }
}
```

## DevOps 和 CI/CD

### CI/CD 流水线设计
```yaml
# .github/workflows/main.yml
name: CI/CD Pipeline

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main ]

env:
  NODE_VERSION: '18'
  GO_VERSION: '1.21'
  DOCKER_REGISTRY: 'ghcr.io'
  IMAGE_NAME: ${{ github.repository }}

jobs:
  # 代码质量检查
  quality-check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Setup Node.js
        uses: actions/setup-node@v4
        with:
          node-version: ${{ env.NODE_VERSION }}
          cache: 'npm'
          cache-dependency-path: frontend/package-lock.json

      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: ${{ env.GO_VERSION }}
          cache: true
          cache-dependency-path: backend/go.sum

      - name: Install dependencies
        run: |
          cd frontend && npm ci
          cd ../backend && go mod download

      - name: Lint and format check
        run: |
          cd frontend && npm run lint
          cd ../backend && golangci-lint run

      - name: Run tests
        run: |
          cd frontend && npm run test:unit
          cd ../backend && go test ./...

      - name: Security scan
        uses: securecodewarrior/github-action-gosec@master
        with:
          args: './backend/...'

  # 构建和推送镜像
  build-and-push:
    needs: quality-check
    runs-on: ubuntu-latest
    if: github.ref == 'refs/heads/main'
    steps:
      - name: Checkout code
        uses: actions/checkout@v4

      - name: Set up Docker Buildx
        uses: docker/setup-buildx-action@v3

      - name: Log in to Container Registry
        uses: docker/login-action@v3
        with:
          registry: ${{ env.DOCKER_REGISTRY }}
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Extract metadata
        id: meta
        uses: docker/metadata-action@v5
        with:
          images: ${{ env.DOCKER_REGISTRY }}/${{ env.IMAGE_NAME }}
          tags: |
            type=ref,event=branch
            type=ref,event=pr
            type=sha,prefix={{branch}}-
            type=raw,value=latest,enable={{is_default_branch}}

      - name: Build and push backend
        uses: docker/build-push-action@v5
        with:
          context: ./backend
          file: ./backend/Dockerfile
          push: true
          tags: ${{ steps.meta.outputs.tags }}-backend
          labels: ${{ steps.meta.outputs.labels }}
          cache-from: type=gha
          cache-to: type=gha,mode=max

      - name: Build and push frontend
        uses: docker/build-push-action@v5
        with:
          context: ./frontend
          file: ./frontend/Dockerfile
          push: true
          tags: ${{ steps.meta.outputs.tags }}-frontend
          labels: ${{ steps.meta.outputs.labels }}
          cache-from: type=gha
          cache-to: type=gha,mode=max

  # 部署到生产环境
  deploy-production:
    needs: build-and-push
    runs-on: ubuntu-latest
    if: github.ref == 'refs/heads/main'
    environment: production
    steps:
      - name: Deploy to production
        run: |
          echo "Deploying to production environment..."
          # 这里会调用部署脚本或Kubernetes API

  # 部署到预发布环境
  deploy-staging:
    needs: build-and-push
    runs-on: ubuntu-latest
    if: github.ref == 'refs/heads/develop'
    environment: staging
    steps:
      - name: Deploy to staging
        run: |
          echo "Deploying to staging environment..."
```

### 基础设施即代码
```typescript
// Terraform 配置
// infrastructure/main.tf
terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }

  backend "s3" {
    bucket = "myapp-terraform-state"
    key    = "infrastructure/terraform.tfstate"
    region = "us-east-1"
  }
}

provider "aws" {
  region = var.aws_region
}

# VPC 配置
module "vpc" {
  source = "./modules/vpc"

  name = "myapp-vpc"
  cidr = "10.0.0.0/16"

  azs             = ["us-east-1a", "us-east-1b", "us-east-1c"]
  private_subnets = ["10.0.1.0/24", "10.0.2.0/24", "10.0.3.0/24"]
  public_subnets  = ["10.0.101.0/24", "10.0.102.0/24", "10.0.103.0/24"]

  enable_nat_gateway = true
  single_nat_gateway = true
}

# EKS 集群
module "eks" {
  source = "./modules/eks"

  cluster_name    = "myapp-cluster"
  cluster_version = "1.28"

  vpc_id     = module.vpc.vpc_id
  subnet_ids = module.vpc.private_subnets

  # 节点组配置
  node_groups = {
    general = {
      capacity_type  = "ON_DEMAND"
      instance_types = ["t3.medium"]
      scaling_config = {
        desired_size = 2
        max_size     = 10
        min_size     = 1
      }
    }

    spot = {
      capacity_type  = "SPOT"
      instance_types = ["t3.medium", "t3.small"]
      scaling_config = {
        desired_size = 1
        max_size     = 20
        min_size     = 0
      }
    }
  }
}

# RDS PostgreSQL
module "rds" {
  source = "./modules/rds"

  identifier = "myapp-db"

  engine               = "postgres"
  engine_version       = "15.4"
  instance_class       = "db.t3.micro"
  allocated_storage    = 20
  max_allocated_storage = 100

  db_name  = "myapp"
  username = "myapp"
  port     = 5432

  vpc_security_group_ids = [aws_security_group.rds.id]
  db_subnet_group_name   = aws_db_subnet_group.rds.name

  backup_retention_period = 7
  backup_window          = "03:00-04:00"
  maintenance_window     = "sun:04:00-sun:05:00"

  multi_az = false
}

# Redis 缓存
module "redis" {
  source = "./modules/redis"

  cluster_id      = "myapp-cache"
  engine_version  = "7.0"
  node_type       = "cache.t3.micro"
  num_cache_nodes = 1

  subnet_group_name = aws_elasticache_subnet_group.redis.name
  security_group_ids = [aws_security_group.redis.id]
}

# S3 存储桶
module "s3" {
  source = "./modules/s3"

  bucket_name = "myapp-storage-${var.environment}"

  versioning = {
    enabled = true
  }

  server_side_encryption_configuration = {
    rule = {
      apply_server_side_encryption_by_default = {
        sse_algorithm = "AES256"
      }
    }
  }
}
```

## 容器化和编排

### Docker 多阶段构建
```dockerfile
# backend/Dockerfile
# 构建阶段
FROM golang:1.21-alpine AS builder

WORKDIR /app

# 安装依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o main \
    ./cmd/api

# 运行阶段
FROM alpine:latest

# 安装ca-certificates用于HTTPS请求
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# 从构建阶段复制二进制文件
COPY --from=builder /app/main .

# 复制配置文件
COPY --from=builder /app/configs ./configs

# 创建非root用户
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

CMD ["./main"]
```

```dockerfile
# frontend/Dockerfile
# 构建阶段
FROM node:18-alpine AS builder

WORKDIR /app

# 复制package文件
COPY package*.json ./

# 安装依赖
RUN npm ci --only=production

# 复制源代码
COPY . .

# 构建应用
RUN npm run build

# 运行阶段 - 使用nginx
FROM nginx:alpine

# 复制构建产物
COPY --from=builder /app/dist /usr/share/nginx/html

# 复制nginx配置
COPY nginx.conf /etc/nginx/nginx.conf

EXPOSE 80

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost/health || exit 1

CMD ["nginx", "-g", "daemon off;"]
```

### Kubernetes 部署
```yaml
# k8s/backend-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: backend-deployment
  labels:
    app: backend
spec:
  replicas: 3
  selector:
    matchLabels:
      app: backend
  template:
    metadata:
      labels:
        app: backend
    spec:
      containers:
      - name: backend
        image: ghcr.io/myorg/myapp/backend:latest
        ports:
        - containerPort: 8080
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: db-secret
              key: database-url
        - name: REDIS_URL
          valueFrom:
            secretKeyRef:
              name: redis-secret
              key: redis-url
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: jwt-secret
              key: secret
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        startupProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          failureThreshold: 30
          periodSeconds: 10

---
apiVersion: v1
kind: Service
metadata:
  name: backend-service
spec:
  selector:
    app: backend
  ports:
  - port: 80
    targetPort: 8080
  type: ClusterIP

---
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: backend-ingress
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
    cert-manager.io/cluster-issuer: "letsencrypt-prod"
spec:
  ingressClassName: nginx
  tls:
  - hosts:
    - api.myapp.com
    secretName: api-tls
  rules:
  - host: api.myapp.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: backend-service
            port:
              number: 80
```

### Helm Chart
```yaml
# Chart.yaml
apiVersion: v2
name: myapp
description: A Helm chart for MyApp
type: application
version: 0.1.0
appVersion: "1.0.0"

# values.yaml
global:
  imageRegistry: ghcr.io
  imagePullSecrets: []
  storageClass: ""

image:
  repository: myorg/myapp
  tag: ""
  pullPolicy: IfNotPresent

replicaCount: 1

service:
  type: ClusterIP
  port: 80

ingress:
  enabled: true
  className: ""
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
  hosts:
    - host: myapp.local
      paths:
        - path: /
          pathType: Prefix
  tls: []

resources:
  limits:
    cpu: 100m
    memory: 128Mi
  requests:
    cpu: 100m
    memory: 128Mi

autoscaling:
  enabled: false
  minReplicas: 1
  maxReplicas: 100
  targetCPUUtilizationPercentage: 80

nodeSelector: {}

tolerations: []

affinity: {}
```

## 监控和可观测性

### 指标收集
```typescript
// metrics/prometheus.ts
import promClient from 'prom-client'

// 创建注册表
const register = new promClient.Registry()

// 启用默认指标收集
promClient.collectDefaultMetrics({ register })

// HTTP 请求指标
export const httpRequestDuration = new promClient.Histogram({
  name: 'http_request_duration_seconds',
  help: 'Duration of HTTP requests in seconds',
  labelNames: ['method', 'route', 'status_code'],
  buckets: [0.1, 0.5, 1, 2, 5, 10]
})

export const httpRequestsTotal = new promClient.Counter({
  name: 'http_requests_total',
  help: 'Total number of HTTP requests',
  labelNames: ['method', 'route', 'status_code']
})

// 数据库连接池指标
export const dbConnectionsActive = new promClient.Gauge({
  name: 'db_connections_active',
  help: 'Number of active database connections'
})

export const dbQueryDuration = new promClient.Histogram({
  name: 'db_query_duration_seconds',
  help: 'Duration of database queries in seconds',
  labelNames: ['query_type', 'table'],
  buckets: [0.001, 0.01, 0.1, 0.5, 1, 2, 5]
})

// 业务指标
export const usersRegistered = new promClient.Counter({
  name: 'users_registered_total',
  help: 'Total number of registered users'
})

export const postsCreated = new promClient.Counter({
  name: 'posts_created_total',
  help: 'Total number of posts created'
})

// 中间件：收集HTTP指标
export function metricsMiddleware() {
  return async (req: Request, res: Response, next: NextFunction) => {
    const start = Date.now()
    const { method, route } = req

    res.on('finish', () => {
      const duration = (Date.now() - start) / 1000
      const statusCode = res.statusCode.toString()

      httpRequestDuration
        .labels(method, route.path || '/', statusCode)
        .observe(duration)

      httpRequestsTotal
        .labels(method, route.path || '/', statusCode)
        .inc()
    })

    next()
  }
}
```

### 分布式追踪
```typescript
// tracing/jaeger.ts
import { initTracer } from 'jaeger-client'

// 初始化追踪器
export const tracer = initTracer({
  serviceName: 'myapp-backend',
  sampler: {
    type: 'const',
    param: 1, // 采样率 100%
  },
  reporter: {
    collectorEndpoint: 'http://jaeger-collector:14268/api/traces',
    logSpans: true,
  },
}, {
  tags: {
    'myapp.version': process.env.npm_package_version,
  },
})

// 追踪中间件
export function tracingMiddleware() {
  return (req: Request, res: Response, next: NextFunction) => {
    const span = tracer.startSpan('http_request', {
      tags: {
        'http.method': req.method,
        'http.url': req.url,
        'component': 'http',
      },
    })

    // 将span添加到请求上下文
    req.span = span

    res.on('finish', () => {
      span.setTag('http.status_code', res.statusCode)
      span.finish()
    })

    next()
  }
}

// 数据库查询追踪
export function traceDatabaseQuery(operation: string, table: string) {
  return async function traceDecorator(target: any, propertyKey: string, descriptor: PropertyDescriptor) {
    const originalMethod = descriptor.value

    descriptor.value = async function (...args: any[]) {
      const span = tracer.startSpan(`db.${operation}`, {
        tags: {
          'db.table': table,
          'db.operation': operation,
          'component': 'database',
        },
      })

      try {
        const result = await originalMethod.apply(this, args)
        span.setTag('db.rows_affected', result?.length || 0)
        return result
      } catch (error) {
        span.setTag('error', true)
        span.log({ 'error.message': error.message })
        throw error
      } finally {
        span.finish()
      }
    }

    return descriptor
  }
}
```

### 日志聚合
```typescript
// logger/structured-logger.ts
import winston from 'winston'
import DailyRotateFile from 'winston-daily-rotate-file'

// 日志格式化器
const logFormat = winston.format.combine(
  winston.format.timestamp(),
  winston.format.errors({ stack: true }),
  winston.format.json(),
  winston.format.printf(({ timestamp, level, message, ...meta }) => {
    return JSON.stringify({
      timestamp,
      level,
      message,
      service: 'myapp-backend',
      version: process.env.npm_package_version,
      ...meta,
    })
  })
)

// 传输配置
const transports = [
  // 控制台输出 (开发环境)
  new winston.transports.Console({
    level: process.env.LOG_LEVEL || 'info',
    format: winston.format.combine(
      winston.format.colorize(),
      winston.format.simple()
    ),
  }),

  // 文件输出 (生产环境)
  new DailyRotateFile({
    filename: 'logs/app-%DATE%.log',
    datePattern: 'YYYY-MM-DD',
    maxSize: '20m',
    maxFiles: '14d',
    format: logFormat,
  }),

  // 错误日志
  new DailyRotateFile({
    filename: 'logs/error-%DATE%.log',
    datePattern: 'YYYY-MM-DD',
    level: 'error',
    maxSize: '20m',
    maxFiles: '30d',
    format: logFormat,
  }),
]

// 创建logger实例
export const logger = winston.createLogger({
  level: process.env.LOG_LEVEL || 'info',
  format: logFormat,
  transports,
  exceptionHandlers: [
    new DailyRotateFile({
      filename: 'logs/exceptions-%DATE%.log',
      datePattern: 'YYYY-MM-DD',
    }),
  ],
  rejectionHandlers: [
    new DailyRotateFile({
      filename: 'logs/rejections-%DATE%.log',
      datePattern: 'YYYY-MM-DD',
    }),
  ],
})

// 请求日志中间件
export function requestLogger() {
  return (req: Request, res: Response, next: NextFunction) => {
    const start = Date.now()

    res.on('finish', () => {
      const duration = Date.now() - start

      logger.info('HTTP Request', {
        method: req.method,
        url: req.url,
        statusCode: res.statusCode,
        duration,
        userAgent: req.get('User-Agent'),
        ip: req.ip,
        userId: req.user?.id,
      })
    })

    next()
  }
}

// 结构化日志辅助函数
export const log = {
  info: (message: string, meta?: any) => logger.info(message, meta),
  warn: (message: string, meta?: any) => logger.warn(message, meta),
  error: (message: string, error?: Error, meta?: any) => {
    logger.error(message, {
      error: error?.message,
      stack: error?.stack,
      ...meta,
    })
  },
  debug: (message: string, meta?: any) => logger.debug(message, meta),
}
```

### 告警配置
```yaml
# alertmanager.yml
global:
  smtp_smarthost: 'smtp.gmail.com:587'
  smtp_from: 'alerts@myapp.com'
  smtp_auth_username: 'alerts@myapp.com'
  smtp_auth_password: 'your-password'

route:
  group_by: ['alertname']
  group_wait: 10s
  group_interval: 10s
  repeat_interval: 1h
  receiver: 'email-notifications'
  routes:
  - match:
      severity: critical
    receiver: 'pagerduty-critical'
  - match:
      severity: warning
    receiver: 'slack-warnings'

receivers:
- name: 'email-notifications'
  email_configs:
  - to: 'devops@myapp.com'
    send_resolved: true

- name: 'slack-warnings'
  slack_configs:
  - api_url: 'https://hooks.slack.com/services/YOUR/SLACK/WEBHOOK'
    channel: '#alerts'
    send_resolved: true

- name: 'pagerduty-critical'
  pagerduty_configs:
  - routing_key: 'your-pagerduty-integration-key'
    send_resolved: true
```

```yaml
# prometheus/alerts.yml
groups:
- name: myapp-alerts
  rules:
  # HTTP 错误率告警
  - alert: HighErrorRate
    expr: rate(http_requests_total{status_code=~"5.."}[5m]) / rate(http_requests_total[5m]) > 0.05
    for: 5m
    labels:
      severity: critical
    annotations:
      summary: "High error rate detected"
      description: "Error rate is {{ $value }}% for the last 5 minutes"

  # 响应时间告警
  - alert: HighLatency
    expr: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m])) > 2
    for: 5m
    labels:
      severity: warning
    annotations:
      summary: "High response latency"
      description: "95th percentile response time is {{ $value }}s"

  # 数据库连接池告警
  - alert: DatabaseConnectionPoolExhausted
    expr: db_connections_active / db_connections_max > 0.9
    for: 2m
    labels:
      severity: critical
    annotations:
      summary: "Database connection pool exhausted"
      description: "Connection pool usage is {{ $value }}%"

  # 磁盘空间告警
  - alert: DiskSpaceLow
    expr: (1 - node_filesystem_avail_bytes / node_filesystem_size_bytes) > 0.85
    for: 5m
    labels:
      severity: warning
    annotations:
      summary: "Low disk space"
      description: "Disk usage is {{ $value }}%"

  # 内存使用告警
  - alert: HighMemoryUsage
    expr: (1 - node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes) > 0.9
    for: 5m
    labels:
      severity: warning
    annotations:
      summary: "High memory usage"
      description: "Memory usage is {{ $value }}%"
```

## 性能优化和扩展

### 缓存策略
```typescript
// cache/multi-level-cache.ts
import Redis from 'ioredis'
import NodeCache from 'node-cache'

interface CacheConfig {
  ttl: number
  prefix: string
  redis?: Redis.RedisOptions
}

export class MultiLevelCache {
  private l1Cache: NodeCache
  private l2Cache?: Redis
  private config: CacheConfig

  constructor(config: CacheConfig) {
    this.config = config

    // L1 缓存：内存缓存
    this.l1Cache = new NodeCache({
      stdTTL: config.ttl,
      checkperiod: config.ttl / 10,
      maxKeys: 10000
    })

    // L2 缓存：Redis 缓存
    if (config.redis) {
      this.l2Cache = new Redis(config.redis)
    }
  }

  async get<T>(key: string): Promise<T | null> {
    const cacheKey = `${this.config.prefix}:${key}`

    // 先检查 L1 缓存
    let value = this.l1Cache.get<T>(cacheKey)
    if (value !== undefined) {
      return value
    }

    // 检查 L2 缓存
    if (this.l2Cache) {
      const redisValue = await this.l2Cache.get(cacheKey)
      if (redisValue) {
        value = JSON.parse(redisValue)
        // 回填 L1 缓存
        this.l1Cache.set(cacheKey, value, this.config.ttl)
        return value
      }
    }

    return null
  }

  async set<T>(key: string, value: T, ttl?: number): Promise<void> {
    const cacheKey = `${this.config.prefix}:${key}`
    const expireTime = ttl || this.config.ttl

    // 设置 L1 缓存
    this.l1Cache.set(cacheKey, value, expireTime)

    // 设置 L2 缓存
    if (this.l2Cache) {
      await this.l2Cache.setex(cacheKey, expireTime, JSON.stringify(value))
    }
  }

  async del(key: string): Promise<void> {
    const cacheKey = `${this.config.prefix}:${key}`

    // 删除 L1 缓存
    this.l1Cache.del(cacheKey)

    // 删除 L2 缓存
    if (this.l2Cache) {
      await this.l2Cache.del(cacheKey)
    }
  }

  async invalidatePattern(pattern: string): Promise<void> {
    // 删除 L1 缓存中的匹配项
    const keys = this.l1Cache.keys()
    const matchingKeys = keys.filter(key => key.includes(pattern))
    this.l1Cache.del(matchingKeys)

    // 删除 L2 缓存中的匹配项
    if (this.l2Cache) {
      const redisKeys = await this.l2Cache.keys(`${this.config.prefix}:${pattern}*`)
      if (redisKeys.length > 0) {
        await this.l2Cache.del(redisKeys)
      }
    }
  }

  // 缓存预热
  async warmup(keys: string[], fetcher: (key: string) => Promise<any>): Promise<void> {
    for (const key of keys) {
      const value = await fetcher(key)
      await this.set(key, value)
    }
  }

  // 缓存统计
  getStats() {
    const l1Stats = this.l1Cache.getStats()

    return {
      l1: {
        keys: l1Stats.keys,
        hits: l1Stats.hits,
        misses: l1Stats.misses,
        hitRate: l1Stats.hits / (l1Stats.hits + l1Stats.misses) || 0
      },
      l2: this.l2Cache ? {
        connected: this.l2Cache.status === 'ready'
      } : null
    }
  }
}
```

### 数据库读写分离
```typescript
// database/read-write-split.ts
import { Sequelize } from 'sequelize'

interface DatabaseConfig {
  write: {
    host: string
    port: number
    database: string
    username: string
    password: string
  }
  read: Array<{
    host: string
    port: number
    database: string
    username: string
    password: string
  }>
  options: {
    dialect: 'postgres'
    pool: {
      max: number
      min: number
      acquire: number
      idle: number
    }
    logging: boolean
  }
}

export class ReadWriteSplitSequelize {
  private writeConnection: Sequelize
  private readConnections: Sequelize[]
  private readIndex = 0

  constructor(config: DatabaseConfig) {
    // 写连接
    this.writeConnection = new Sequelize({
      ...config.write,
      ...config.options
    })

    // 读连接池
    this.readConnections = config.read.map(readConfig =>
      new Sequelize({
        ...readConfig,
        ...config.options
      })
    )
  }

  // 写操作使用主库
  getWriteConnection(): Sequelize {
    return this.writeConnection
  }

  // 读操作使用从库 (轮询)
  getReadConnection(): Sequelize {
    const connection = this.readConnections[this.readIndex]
    this.readIndex = (this.readIndex + 1) % this.readConnections.length
    return connection
  }

  // 事务操作使用主库
  async transaction(callback: (transaction: Transaction) => Promise<any>) {
    return this.writeConnection.transaction(callback)
  }

  // 健康检查
  async healthCheck(): Promise<{
    write: boolean
    read: boolean[]
  }> {
    const writeHealth = await this.checkConnection(this.writeConnection)
    const readHealth = await Promise.all(
      this.readConnections.map(conn => this.checkConnection(conn))
    )

    return {
      write: writeHealth,
      read: readHealth
    }
  }

  private async checkConnection(connection: Sequelize): Promise<boolean> {
    try {
      await connection.authenticate()
      return true
    } catch {
      return false
    }
  }

  // 优雅关闭
  async close(): Promise<void> {
    await Promise.all([
      this.writeConnection.close(),
      ...this.readConnections.map(conn => conn.close())
    ])
  }
}

// 使用示例
const db = new ReadWriteSplitSequelize(config)

// 写操作
app.post('/users', async (req, res) => {
  const transaction = await db.getWriteConnection().transaction()
  try {
    const user = await User.create(req.body, { transaction })
    await transaction.commit()
    res.json(user)
  } catch (error) {
    await transaction.rollback()
    res.status(500).json({ error: 'Failed to create user' })
  }
})

// 读操作
app.get('/users', async (req, res) => {
  const users = await User.findAll({
    // 使用读库
    useMaster: false
  })
  res.json(users)
})
```

### CDN 和静态资源优化
```typescript
// cdn/cloudfront.ts
import AWS from 'aws-sdk'

interface CDNConfig {
  distributionId: string
  region: string
  credentials: {
    accessKeyId: string
    secretAccessKey: string
  }
}

export class CloudFrontManager {
  private cloudfront: AWS.CloudFront
  private distributionId: string

  constructor(config: CDNConfig) {
    AWS.config.update({
      region: config.region,
      credentials: new AWS.Credentials(
        config.credentials.accessKeyId,
        config.credentials.secretAccessKey
      )
    })

    this.cloudfront = new AWS.CloudFront()
    this.distributionId = config.distributionId
  }

  // 使缓存失效
  async invalidateCache(paths: string[]): Promise<string> {
    const params = {
      DistributionId: this.distributionId,
      InvalidationBatch: {
        CallerReference: Date.now().toString(),
        Paths: {
          Quantity: paths.length,
          Items: paths
        }
      }
    }

    const result = await this.cloudfront.createInvalidation(params).promise()
    return result.Invalidation?.Id || ''
  }

  // 获取分发信息
  async getDistribution(): Promise<AWS.CloudFront.Distribution> {
    const params = {
      Id: this.distributionId
    }

    const result = await this.cloudfront.getDistribution(params).promise()
    return result.Distribution!
  }

  // 更新分发配置
  async updateDistribution(config: Partial<AWS.CloudFront.DistributionConfig>): Promise<void> {
    const current = await this.getDistribution()

    const params = {
      Id: this.distributionId,
      DistributionConfig: {
        ...current.DistributionConfig,
        ...config
      },
      IfMatch: current.ETag
    }

    await this.cloudfront.updateDistribution(params).promise()
  }
}

// 静态资源优化中间件
export function staticOptimizationMiddleware() {
  return (req: Request, res: Response, next: NextFunction) => {
    // 设置缓存头
    if (req.path.match(/\.(css|js|png|jpg|jpeg|gif|ico|svg|woff|woff2)$/)) {
      // 静态资源缓存1年
      res.setHeader('Cache-Control', 'public, max-age=31536000, immutable')

      // 添加 ETag
      const etag = generateETag(req.path + req.headers['if-none-match'])
      res.setHeader('ETag', etag)

      // 检查 If-None-Match
      if (req.headers['if-none-match'] === etag) {
        res.status(304).end()
        return
      }
    }

    // 启用压缩
    if (req.path.match(/\.(css|js|html|json)$/)) {
      res.setHeader('Content-Encoding', 'gzip')
    }

    next()
  }
}

function generateETag(content: string): string {
  return `"${crypto.createHash('md5').update(content).digest('hex')}"`
}
```

这个架构和部署技能提供了完整的项目架构设计和部署规范，涵盖了从微服务设计到监控告警的各个方面。需要配合其他具体的技术栈技能来实施。