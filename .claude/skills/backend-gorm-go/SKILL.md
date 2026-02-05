---
name: backend-gorm-go
description: 专业的Go后端开发技能，涵盖GORM ORM、RESTful API设计、微服务架构、数据库迁移、中间件开发、安全认证、性能优化等。适用于大型Go项目开发。
---

# Go + GORM 后端开发技能

为2万行级别的Go后端项目提供完整的开发规范和技术指导。

## 项目架构设计

### 目录结构标准
```
backend/
├── cmd/                    # 应用入口
│   ├── api/               # API服务器
│   └── worker/            # 后台任务
├── internal/               # 私有应用代码
│   ├── config/            # 配置管理
│   ├── database/          # 数据库层
│   ├── models/            # 数据模型
│   ├── repositories/      # 数据访问层
│   ├── services/          # 业务逻辑层
│   ├── handlers/          # HTTP处理器
│   ├── middleware/        # 中间件
│   └── utils/             # 工具函数
├── pkg/                   # 可复用的包
├── api/                   # API定义
├── scripts/               # 脚本文件
├── migrations/            # 数据库迁移
├── test/                  # 测试文件
└── docs/                  # 文档
```

### 分层架构模式
- **Repository层**: 封装数据访问逻辑
- **Service层**: 实现业务规则和事务管理
- **Handler层**: 处理HTTP请求和响应
- **Middleware层**: 认证、日志、CORS等横切关注点

## GORM 高级用法

### 模型定义标准
```go
// models/user.go
type User struct {
    BaseModel
    Email       string     `gorm:"uniqueIndex;size:255;not null" json:"email"`
    Username    string     `gorm:"uniqueIndex;size:50;not null" json:"username"`
    Password    string     `gorm:"size:255;not null" json:"-"` // 不序列化
    FirstName   string     `gorm:"size:50" json:"first_name"`
    LastName    string     `gorm:"size:50" json:"last_name"`
    Role        UserRole   `gorm:"type:varchar(20);default:'user'" json:"role"`
    IsActive    bool       `gorm:"default:true" json:"is_active"`
    LastLoginAt *time.Time `json:"last_login_at"`

    // 关联关系
    Profile     *UserProfile `gorm:"foreignKey:UserID" json:"profile,omitempty"`
    Posts       []Post       `gorm:"foreignKey:AuthorID" json:"posts,omitempty"`
}

// 自定义基础模型
type BaseModel struct {
    ID        uint           `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
```

### 关联关系处理
```go
// Preload策略
func (r *UserRepository) GetUserWithProfile(userID uint) (*User, error) {
    var user User
    err := r.db.Preload("Profile").Preload("Posts", func(db *gorm.DB) *gorm.DB {
        return db.Order("created_at DESC").Limit(10)
    }).First(&user, userID).Error
    return &user, err
}

// 关联创建
func (r *UserRepository) CreateUserWithProfile(user *User, profile *UserProfile) error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        if err := tx.Create(user).Error; err != nil {
            return err
        }
        profile.UserID = user.ID
        return tx.Create(profile).Error
    })
}
```

### 查询优化技巧
```go
// 分页查询
type Pagination struct {
    Page     int `form:"page" binding:"min=1"`
    PageSize int `form:"page_size" binding:"min=1,max=100"`
}

func (r *UserRepository) GetUsers(pagination Pagination, filters map[string]interface{}) ([]User, int64, error) {
    var users []User
    var total int64

    query := r.db.Model(&User{})

    // 动态过滤
    for key, value := range filters {
        query = query.Where(key+" = ?", value)
    }

    // 计算总数
    if err := query.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    // 分页查询
    offset := (pagination.Page - 1) * pagination.PageSize
    err := query.Offset(offset).Limit(pagination.PageSize).
        Preload("Profile").Find(&users).Error

    return users, total, err
}
```

## API 设计规范

### RESTful 路由设计
```go
// routes/user.go
func SetupUserRoutes(router *gin.RouterGroup, handler *UserHandler) {
    users := router.Group("/users")
    {
        users.GET("", handler.ListUsers)           // GET /users
        users.POST("", handler.CreateUser)         // POST /users
        users.GET("/:id", handler.GetUser)         // GET /users/:id
        users.PUT("/:id", handler.UpdateUser)      // PUT /users/:id
        users.DELETE("/:id", handler.DeleteUser)   // DELETE /users/:id

        // 子资源
        users.GET("/:id/posts", handler.GetUserPosts)     // GET /users/:id/posts
        users.POST("/:id/follow", handler.FollowUser)     // POST /users/:id/follow
        users.DELETE("/:id/follow", handler.UnfollowUser) // DELETE /users/:id/follow
    }
}
```

### 请求/响应结构
```go
// dto/user.go
type CreateUserRequest struct {
    Email    string `json:"email" binding:"required,email,max=255"`
    Username string `json:"username" binding:"required,min=3,max=50,alphanum"`
    Password string `json:"password" binding:"required,min=8,max=128"`
    Role     string `json:"role" binding:"omitempty,oneof=admin user moderator"`
}

type UserResponse struct {
    ID        uint      `json:"id"`
    Email     string    `json:"email"`
    Username  string    `json:"username"`
    FirstName string    `json:"first_name"`
    LastName  string    `json:"last_name"`
    Role      string    `json:"role"`
    IsActive  bool      `json:"is_active"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type PaginatedResponse[T any] struct {
    Data       []T     `json:"data"`
    Pagination struct {
        Page     int `json:"page"`
        PageSize int `json:"page_size"`
        Total    int `json:"total"`
        Pages    int `json:"pages"`
    } `json:"pagination"`
}
```

### 错误处理
```go
// errors/app_error.go
type AppError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details interface{} `json:"details,omitempty"`
}

func (e *AppError) Error() string {
    return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// 预定义错误
var (
    ErrNotFound     = &AppError{Code: "NOT_FOUND", Message: "Resource not found"}
    ErrUnauthorized = &AppError{Code: "UNAUTHORIZED", Message: "Unauthorized access"}
    ErrValidation   = func(details interface{}) *AppError {
        return &AppError{Code: "VALIDATION_ERROR", Message: "Validation failed", Details: details}
    }
)

// middleware/error_handler.go
func ErrorHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()

        if len(c.Errors) > 0 {
            err := c.Errors.Last()
            if appErr, ok := err.Err.(*AppError); ok {
                c.JSON(getHTTPStatus(appErr.Code), appErr)
                return
            }
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
        }
    }
}
```

## 认证与授权

### JWT 认证实现
```go
// middleware/auth.go
type AuthMiddleware struct {
    jwtSecret []byte
    userRepo  repository.UserRepository
}

func (m *AuthMiddleware) JWTAuth() gin.HandlerFunc {
    return func(c *gin.Context) {
        tokenString := c.GetHeader("Authorization")
        if tokenString == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, ErrUnauthorized)
            return
        }

        // 移除 "Bearer " 前缀
        if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
            tokenString = tokenString[7:]
        }

        // 解析token
        token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
            return m.jwtSecret, nil
        })

        if err != nil || !token.Valid {
            c.AbortWithStatusJSON(http.StatusUnauthorized, ErrUnauthorized)
            return
        }

        // 从token中提取claims
        if claims, ok := token.Claims.(jwt.MapClaims); ok {
            userID := uint(claims["user_id"].(float64))
            user, err := m.userRepo.GetByID(userID)
            if err != nil {
                c.AbortWithStatusJSON(http.StatusUnauthorized, ErrUnauthorized)
                return
            }

            c.Set("user", user)
        }

        c.Next()
    }
}
```

### 角色权限控制
```go
// middleware/rbac.go
type RBACMiddleware struct {
    enforcer *casbin.Enforcer
}

func (m *RBACMiddleware) RequirePermission(obj, act string) gin.HandlerFunc {
    return func(c *gin.Context) {
        user, exists := c.Get("user")
        if !exists {
            c.AbortWithStatusJSON(http.StatusUnauthorized, ErrUnauthorized)
            return
        }

        u := user.(*models.User)
        role := string(u.Role)

        // 检查权限
        if ok, _ := m.enforcer.Enforce(role, obj, act); !ok {
            c.AbortWithStatusJSON(http.StatusForbidden,
                &AppError{Code: "FORBIDDEN", Message: "Insufficient permissions"})
            return
        }

        c.Next()
    }
}

// 使用示例
users.PUT("/:id", authMiddleware.JWTAuth(),
    rbacMiddleware.RequirePermission("user", "update"), handler.UpdateUser)
```

## 数据库迁移与种子数据

### 迁移文件结构
```go
// migrations/20240101000001_create_users_table.go
func (m *CreateUsersTable) Up() error {
    return m.DB.Exec(`
        CREATE TABLE users (
            id BIGSERIAL PRIMARY KEY,
            email VARCHAR(255) UNIQUE NOT NULL,
            username VARCHAR(50) UNIQUE NOT NULL,
            password VARCHAR(255) NOT NULL,
            first_name VARCHAR(50),
            last_name VARCHAR(50),
            role VARCHAR(20) DEFAULT 'user',
            is_active BOOLEAN DEFAULT TRUE,
            last_login_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            deleted_at TIMESTAMP
        );

        CREATE INDEX idx_users_email ON users(email);
        CREATE INDEX idx_users_username ON users(username);
        CREATE INDEX idx_users_deleted_at ON users(deleted_at);
    `).Error
}

func (m *CreateUsersTable) Down() error {
    return m.DB.Exec(`DROP TABLE IF EXISTS users`).Error
}
```

### 种子数据
```go
// seeds/admin_user.go
func SeedAdminUser(db *gorm.DB) error {
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte("Admin123!"), bcrypt.DefaultCost)
    if err != nil {
        return err
    }

    admin := &models.User{
        Email:    "admin@example.com",
        Username: "admin",
        Password: string(hashedPassword),
        Role:     models.RoleAdmin,
        IsActive: true,
    }

    return db.FirstOrCreate(admin, models.User{Email: admin.Email}).Error
}
```

## 测试策略

### 单元测试
```go
// repositories/user_repository_test.go
func TestUserRepository_GetByID(t *testing.T) {
    // Setup test database
    db, cleanup := setupTestDB(t)
    defer cleanup()

    repo := repositories.NewUserRepository(db)

    // Create test user
    user := &models.User{
        Email:    "test@example.com",
        Username: "testuser",
        Password: "password123",
    }
    err := repo.Create(user)
    require.NoError(t, err)

    // Test GetByID
    found, err := repo.GetByID(user.ID)
    require.NoError(t, err)
    assert.Equal(t, user.Email, found.Email)
    assert.Equal(t, user.Username, found.Username)
}
```

### 集成测试
```go
// handlers/user_handler_test.go
func TestUserHandler_CreateUser(t *testing.T) {
    // Setup test server
    router, cleanup := setupTestServer(t)
    defer cleanup()

    // Test data
    userData := `{
        "email": "newuser@example.com",
        "username": "newuser",
        "password": "password123"
    }`

    // Make request
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/api/v1/users", strings.NewReader(userData))
    req.Header.Set("Content-Type", "application/json")

    router.ServeHTTP(w, req)

    // Assertions
    assert.Equal(t, http.StatusCreated, w.Code)

    var response map[string]interface{}
    err := json.Unmarshal(w.Body.Bytes(), &response)
    require.NoError(t, err)
    assert.Equal(t, "newuser@example.com", response["email"])
}
```

## 性能优化

### 数据库查询优化
- 使用索引：为常用查询字段创建合适的索引
- 查询分页：避免一次性加载大量数据
- 连接池：配置合适的数据库连接池参数
- 缓存策略：对热点数据使用Redis缓存

### 并发处理
```go
// services/user_service.go
func (s *UserService) BulkCreateUsers(users []*models.User) error {
    // 使用goroutine池进行并发处理
    pool := pond.New(10, 1000, pond.MinWorkers(5))

    var wg sync.WaitGroup
    var mu sync.Mutex
    var errors []error

    for _, user := range users {
        wg.Add(1)
        pool.Submit(func() {
            defer wg.Done()

            if err := s.repo.Create(user); err != nil {
                mu.Lock()
                errors = append(errors, err)
                mu.Unlock()
            }
        })
    }

    wg.Wait()

    if len(errors) > 0 {
        return fmt.Errorf("bulk create failed: %v", errors)
    }

    return nil
}
```

### 监控和日志
```go
// middleware/metrics.go
func MetricsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        path := c.Request.URL.Path

        c.Next()

        duration := time.Since(start)
        status := c.Writer.Status()

        // 记录请求指标
        requestCount.WithLabelValues(path, strconv.Itoa(status)).Inc()
        requestDuration.WithLabelValues(path).Observe(duration.Seconds())
    }
}

// middleware/logger.go
func LoggerMiddleware() gin.HandlerFunc {
    return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
        return fmt.Sprintf("[%s] %s %s %d %s %s\n",
            param.TimeStamp.Format("2006/01/02 15:04:05"),
            param.Method,
            param.Path,
            param.StatusCode,
            param.Latency,
            param.ClientIP,
        )
    })
}
```

## 部署配置

### Docker 配置
```dockerfile
# Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
COPY --from=builder /app/configs ./configs

EXPOSE 8080
CMD ["./main"]
```

### 环境配置管理
```go
// config/config.go
type Config struct {
    Server   ServerConfig   `yaml:"server"`
    Database DatabaseConfig `yaml:"database"`
    Redis    RedisConfig    `yaml:"redis"`
    JWT      JWTConfig      `yaml:"jwt"`
}

type ServerConfig struct {
    Port         string        `yaml:"port"`
    ReadTimeout  time.Duration `yaml:"read_timeout"`
    WriteTimeout time.Duration `yaml:"write_timeout"`
}

func LoadConfig() (*Config, error) {
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath("./configs")

    if err := viper.ReadInConfig(); err != nil {
        return nil, err
    }

    var config Config
    if err := viper.Unmarshal(&config); err != nil {
        return nil, err
    }

    return &config, nil
}
```

这个后端技能提供了完整的Go + GORM开发规范，涵盖了从项目架构到部署的各个方面。需要配合前端、数据库等其他技能一起使用。