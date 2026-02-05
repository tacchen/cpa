---
name: frontend-vue3
description: 专业的Vue 3前端开发技能，涵盖Composition API、组件系统设计、状态管理(Pinia)、路由(Vue Router)、测试(Vitest)、TypeScript集成、性能优化等。适用于大型Vue项目开发。
---

# Vue 3 + Composition API 前端开发技能

为2万行级别的Vue 3前端项目提供完整的开发规范和技术指导。

## 项目架构设计

### 目录结构标准
```
frontend/
├── public/                 # 静态资源
├── src/
│   ├── assets/            # 样式、图片等资源
│   │   ├── styles/        # 全局样式
│   │   ├── images/        # 图片资源
│   │   └── fonts/         # 字体文件
│   ├── components/        # 可复用组件
│   │   ├── common/        # 通用组件
│   │   ├── layout/        # 布局组件
│   │   ├── forms/         # 表单组件
│   │   └── ui/            # UI组件库
│   ├── views/             # 页面组件
│   │   ├── auth/          # 认证相关页面
│   │   ├── dashboard/     # 仪表板页面
│   │   └── user/          # 用户管理页面
│   ├── composables/       # Composition函数
│   │   ├── api/           # API相关hooks
│   │   ├── auth/          # 认证相关hooks
│   │   └── utils/         # 工具hooks
│   ├── stores/            # 状态管理
│   │   ├── modules/       # 状态模块
│   │   └── index.ts       # 根store
│   ├── router/            # 路由配置
│   │   ├── guards/        # 路由守卫
│   │   └── routes/        # 路由定义
│   ├── types/             # TypeScript类型定义
│   │   ├── api/           # API类型
│   │   ├── components/    # 组件类型
│   │   └── stores/        # 状态类型
│   ├── utils/             # 工具函数
│   │   ├── api/           # API工具
│   │   ├── validation/    # 验证工具
│   │   └── formatters/    # 格式化工具
│   ├── plugins/           # Vue插件
│   ├── directives/        # 自定义指令
│   └── tests/             # 测试文件
├── types/                 # 全局类型定义
├── scripts/               # 构建脚本
├── .env.example          # 环境变量示例
└── index.html            # HTML模板
```

## 组件系统设计

### 组件类型分层
- **基础组件**: Button, Input, Modal等原子级组件
- **复合组件**: Form, Table, Card等组合组件
- **页面组件**: 完整的页面级组件
- **布局组件**: Header, Sidebar, Footer等布局组件

### 组件命名规范
```typescript
// 基础组件: PascalCase + 后缀
// components/ui/ButtonPrimary.vue
// components/ui/InputText.vue

// 复合组件: PascalCase
// components/forms/UserForm.vue
// components/common/DataTable.vue

// 页面组件: PascalCase
// views/UserProfile.vue
// views/Dashboard.vue
```

### 组件结构模板
```vue
<!-- components/ui/ButtonPrimary.vue -->
<template>
  <button
    :class="buttonClasses"
    :disabled="loading || disabled"
    @click="handleClick"
  >
    <LoadingSpinner v-if="loading" size="sm" />
    <slot v-else>{{ label }}</slot>
  </button>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import LoadingSpinner from './LoadingSpinner.vue'

export interface ButtonPrimaryProps {
  variant?: 'primary' | 'secondary' | 'danger'
  size?: 'sm' | 'md' | 'lg'
  loading?: boolean
  disabled?: boolean
  label?: string
}

const props = withDefaults(defineProps<ButtonPrimaryProps>(), {
  variant: 'primary',
  size: 'md',
  loading: false,
  disabled: false,
  label: ''
})

const emit = defineEmits<{
  click: [event: MouseEvent]
}>()

const buttonClasses = computed(() => [
  'btn-primary',
  `btn-${props.variant}`,
  `btn-${props.size}`,
  {
    'btn-loading': props.loading,
    'btn-disabled': props.disabled
  }
])

const handleClick = (event: MouseEvent) => {
  if (!props.loading && !props.disabled) {
    emit('click', event)
  }
}
</script>

<style scoped>
.btn-primary {
  @apply inline-flex items-center justify-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed;
}

.btn-secondary {
  @apply bg-gray-600 hover:bg-gray-700 focus:ring-gray-500;
}

.btn-danger {
  @apply bg-red-600 hover:bg-red-700 focus:ring-red-500;
}

.btn-sm {
  @apply px-3 py-1.5 text-xs;
}

.btn-md {
  @apply px-4 py-2 text-sm;
}

.btn-lg {
  @apply px-6 py-3 text-base;
}
</style>
```

## Composition API 最佳实践

### 自定义 Hook 设计
```typescript
// composables/useApi.ts
import { ref, readonly } from 'vue'
import type { Ref } from 'vue'

export interface ApiState<T> {
  data: Ref<T | null>
  loading: Ref<boolean>
  error: Ref<string | null>
}

export function useApi<T>() {
  const data = ref<T | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  const execute = async <P extends any[]>(
    apiCall: (...args: P) => Promise<T>,
    ...args: P
  ): Promise<T | null> => {
    loading.value = true
    error.value = null

    try {
      data.value = await apiCall(...args)
      return data.value
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'An error occurred'
      return null
    } finally {
      loading.value = false
    }
  }

  const reset = () => {
    data.value = null
    loading.value = false
    error.value = null
  }

  return {
    data: readonly(data),
    loading: readonly(loading),
    error: readonly(error),
    execute,
    reset
  }
}
```

### 业务逻辑 Hook
```typescript
// composables/useUser.ts
import { computed } from 'vue'
import { storeToRefs } from 'pinia'
import { useUserStore } from '@/stores/user'
import { useApi } from './useApi'
import type { User, UpdateUserRequest } from '@/types/api'

export function useUser() {
  const userStore = useUserStore()
  const { user, isAuthenticated } = storeToRefs(userStore)
  const api = useApi()

  const displayName = computed(() => {
    if (!user.value) return ''
    return user.value.firstName && user.value.lastName
      ? `${user.value.firstName} ${user.value.lastName}`
      : user.value.username
  })

  const updateProfile = async (data: UpdateUserRequest) => {
    const result = await api.execute(userStore.updateProfile, data)
    return result
  }

  const changePassword = async (oldPassword: string, newPassword: string) => {
    const result = await api.execute(userStore.changePassword, oldPassword, newPassword)
    return result
  }

  const logout = () => {
    userStore.logout()
  }

  return {
    user: readonly(user),
    isAuthenticated: readonly(isAuthenticated),
    displayName,
    updateProfile: api.execute.bind(null, userStore.updateProfile),
    changePassword: api.execute.bind(null, userStore.changePassword),
    logout,
    loading: api.loading,
    error: api.error
  }
}
```

## 状态管理 (Pinia)

### Store 架构设计
```typescript
// stores/user.ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { User, LoginRequest, RegisterRequest } from '@/types/api'

export const useUserStore = defineStore('user', () => {
  // 状态
  const user = ref<User | null>(null)
  const token = ref<string | null>(null)

  // 计算属性
  const isAuthenticated = computed(() => !!user.value && !!token.value)
  const isAdmin = computed(() => user.value?.role === 'admin')
  const displayName = computed(() => {
    if (!user.value) return ''
    return user.value.firstName && user.value.lastName
      ? `${user.value.firstName} ${user.value.lastName}`
      : user.value.username
  })

  // 动作
  const login = async (credentials: LoginRequest) => {
    try {
      const response = await api.post('/auth/login', credentials)
      user.value = response.data.user
      token.value = response.data.token

      // 持久化token
      localStorage.setItem('auth_token', token.value)

      return response.data
    } catch (error) {
      throw error
    }
  }

  const register = async (userData: RegisterRequest) => {
    try {
      const response = await api.post('/auth/register', userData)
      return response.data
    } catch (error) {
      throw error
    }
  }

  const logout = () => {
    user.value = null
    token.value = null
    localStorage.removeItem('auth_token')
  }

  const fetchProfile = async () => {
    try {
      const response = await api.get('/user/profile')
      user.value = response.data
      return response.data
    } catch (error) {
      throw error
    }
  }

  const updateProfile = async (profileData: Partial<User>) => {
    try {
      const response = await api.put('/user/profile', profileData)
      user.value = response.data
      return response.data
    } catch (error) {
      throw error
    }
  }

  // 初始化 - 从localStorage恢复状态
  const initializeAuth = () => {
    const savedToken = localStorage.getItem('auth_token')
    if (savedToken) {
      token.value = savedToken
      // 验证token有效性
      fetchProfile().catch(() => {
        logout() // token无效，清除状态
      })
    }
  }

  return {
    // 状态
    user,
    token,

    // 计算属性
    isAuthenticated,
    isAdmin,
    displayName,

    // 动作
    login,
    register,
    logout,
    fetchProfile,
    updateProfile,
    initializeAuth
  }
})
```

### 组合式 Store
```typescript
// stores/dashboard.ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { useUserStore } from './user'

export const useDashboardStore = defineStore('dashboard', () => {
  const userStore = useUserStore()

  // 仪表板状态
  const stats = ref({
    totalUsers: 0,
    activeUsers: 0,
    totalPosts: 0,
    recentActivity: []
  })

  const loading = ref(false)

  // 计算属性
  const userGrowth = computed(() => {
    // 计算用户增长率等逻辑
    return 0
  })

  // 动作
  const fetchStats = async () => {
    if (!userStore.isAdmin) return

    loading.value = true
    try {
      const response = await api.get('/admin/stats')
      stats.value = response.data
    } catch (error) {
      console.error('Failed to fetch dashboard stats:', error)
    } finally {
      loading.value = false
    }
  }

  const refreshData = () => {
    fetchStats()
  }

  return {
    stats,
    loading,
    userGrowth,
    fetchStats,
    refreshData
  }
})
```

## 路由管理

### 路由配置
```typescript
// router/index.ts
import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'Home',
    component: () => import('@/views/Home.vue'),
    meta: { requiresAuth: false }
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/auth/Login.vue'),
    meta: { requiresAuth: false, guestOnly: true }
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/auth/Register.vue'),
    meta: { requiresAuth: false, guestOnly: true }
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/views/Dashboard.vue'),
    meta: { requiresAuth: true, roles: ['admin', 'user'] },
    children: [
      {
        path: 'users',
        name: 'UserManagement',
        component: () => import('@/views/dashboard/UserManagement.vue'),
        meta: { requiresAuth: true, roles: ['admin'] }
      },
      {
        path: 'profile',
        name: 'UserProfile',
        component: () => import('@/views/dashboard/UserProfile.vue'),
        meta: { requiresAuth: true }
      }
    ]
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/NotFound.vue')
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
```

### 路由守卫
```typescript
// router/guards/auth.ts
import type { NavigationGuard } from 'vue-router'
import { useUserStore } from '@/stores/user'

export const authGuard: NavigationGuard = (to, from, next) => {
  const userStore = useUserStore()

  // 检查是否需要认证
  if (to.meta.requiresAuth && !userStore.isAuthenticated) {
    next({
      name: 'Login',
      query: { redirect: to.fullPath }
    })
    return
  }

  // 检查访客专用路由
  if (to.meta.guestOnly && userStore.isAuthenticated) {
    next({ name: 'Dashboard' })
    return
  }

  // 检查角色权限
  if (to.meta.roles && !to.meta.roles.includes(userStore.user?.role || '')) {
    next({ name: 'Dashboard' })
    return
  }

  next()
}

// router/guards/loading.ts
import { useLoadingStore } from '@/stores/loading'

export const loadingGuard: NavigationGuard = async (to, from, next) => {
  const loadingStore = useLoadingStore()

  loadingStore.startNavigation()

  try {
    // 执行路由的异步组件加载
    await to.matched.forEach(record => {
      if (record.components) {
        Object.values(record.components).forEach(component => {
          if (typeof component === 'function') {
            return (component as any)()
          }
        })
      }
    })

    next()
  } finally {
    loadingStore.endNavigation()
  }
}
```

## 表单处理和验证

### 表单 Hook
```typescript
// composables/useForm.ts
import { ref, reactive, computed, watch } from 'vue'
import type { Ref, UnwrapRef } from 'vue'

export interface FormField {
  value: any
  error: string | null
  touched: boolean
  rules?: ValidationRule[]
}

export interface ValidationRule {
  validate: (value: any) => boolean
  message: string
}

export function useForm<T extends Record<string, any>>(initialValues: T) {
  const fields = reactive<Record<keyof T, FormField>>({} as any)

  // 初始化字段
  Object.keys(initialValues).forEach(key => {
    const fieldKey = key as keyof T
    fields[fieldKey] = {
      value: initialValues[fieldKey],
      error: null,
      touched: false,
      rules: []
    }
  })

  const values = computed(() => {
    const result = {} as T
    Object.keys(fields).forEach(key => {
      result[key as keyof T] = fields[key as keyof T].value
    })
    return result
  })

  const errors = computed(() => {
    const result = {} as Partial<Record<keyof T, string>>
    Object.keys(fields).forEach(key => {
      const field = fields[key as keyof T]
      if (field.error) {
        result[key as keyof T] = field.error
      }
    })
    return result
  })

  const isValid = computed(() => {
    return Object.values(fields).every(field => !field.error)
  })

  const isDirty = computed(() => {
    return Object.values(fields).some(field => field.touched)
  })

  const validateField = (fieldName: keyof T) => {
    const field = fields[fieldName]
    if (!field.rules) return

    for (const rule of field.rules) {
      if (!rule.validate(field.value)) {
        field.error = rule.message
        return
      }
    }

    field.error = null
  }

  const validate = () => {
    Object.keys(fields).forEach(key => {
      validateField(key as keyof T)
    })
    return isValid.value
  }

  const setFieldValue = (fieldName: keyof T, value: any) => {
    fields[fieldName].value = value
    fields[fieldName].touched = true
    validateField(fieldName)
  }

  const setFieldError = (fieldName: keyof T, error: string | null) => {
    fields[fieldName].error = error
  }

  const reset = () => {
    Object.keys(initialValues).forEach(key => {
      const fieldKey = key as keyof T
      fields[fieldKey].value = initialValues[fieldKey]
      fields[fieldKey].error = null
      fields[fieldKey].touched = false
    })
  }

  return {
    fields,
    values,
    errors,
    isValid,
    isDirty,
    setFieldValue,
    setFieldError,
    validate,
    validateField,
    reset
  }
}
```

### 表单组件
```vue
<!-- components/forms/LoginForm.vue -->
<template>
  <form @submit.prevent="handleSubmit" class="space-y-6">
    <div>
      <label for="email" class="block text-sm font-medium text-gray-700">
        Email
      </label>
      <input
        id="email"
        type="email"
        v-model="form.fields.email.value"
        @blur="form.validateField('email')"
        :class="inputClasses('email')"
        required
      />
      <p v-if="form.fields.email.error" class="mt-1 text-sm text-red-600">
        {{ form.fields.email.error }}
      </p>
    </div>

    <div>
      <label for="password" class="block text-sm font-medium text-gray-700">
        Password
      </label>
      <input
        id="password"
        type="password"
        v-model="form.fields.password.value"
        @blur="form.validateField('password')"
        :class="inputClasses('password')"
        required
      />
      <p v-if="form.fields.password.error" class="mt-1 text-sm text-red-600">
        {{ form.fields.password.error }}
      </p>
    </div>

    <ButtonPrimary
      type="submit"
      :loading="loading"
      :disabled="!form.isValid"
      class="w-full"
    >
      Sign In
    </ButtonPrimary>
  </form>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useForm } from '@/composables/useForm'
import { useUserStore } from '@/stores/user'
import ButtonPrimary from '@/components/ui/ButtonPrimary.vue'
import type { LoginRequest } from '@/types/api'

const router = useRouter()
const userStore = useUserStore()
const loading = ref(false)

const form = useForm<LoginRequest>({
  email: '',
  password: ''
})

// 设置验证规则
form.fields.email.rules = [
  {
    validate: (value: string) => value.length > 0,
    message: 'Email is required'
  },
  {
    validate: (value: string) => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value),
    message: 'Please enter a valid email address'
  }
]

form.fields.password.rules = [
  {
    validate: (value: string) => value.length > 0,
    message: 'Password is required'
  },
  {
    validate: (value: string) => value.length >= 6,
    message: 'Password must be at least 6 characters'
  }
]

const inputClasses = (fieldName: keyof LoginRequest) => [
  'mt-1 block w-full px-3 py-2 border rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500',
  {
    'border-red-300': form.fields[fieldName].error,
    'border-gray-300': !form.fields[fieldName].error
  }
]

const handleSubmit = async () => {
  if (!form.validate()) return

  loading.value = true
  try {
    await userStore.login(form.values)
    await router.push('/dashboard')
  } catch (error) {
    console.error('Login failed:', error)
  } finally {
    loading.value = false
  }
}
</script>
```

## 测试策略

### 组件测试
```typescript
// tests/components/ButtonPrimary.test.ts
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import ButtonPrimary from '@/components/ui/ButtonPrimary.vue'

describe('ButtonPrimary', () => {
  it('renders correctly with default props', () => {
    const wrapper = mount(ButtonPrimary)
    expect(wrapper.classes()).toContain('btn-primary')
    expect(wrapper.classes()).toContain('btn-md')
  })

  it('emits click event when clicked', async () => {
    const wrapper = mount(ButtonPrimary)
    await wrapper.trigger('click')
    expect(wrapper.emitted('click')).toBeTruthy()
  })

  it('shows loading spinner when loading prop is true', async () => {
    const wrapper = mount(ButtonPrimary, {
      props: { loading: true }
    })
    expect(wrapper.findComponent({ name: 'LoadingSpinner' }).exists()).toBe(true)
  })

  it('does not emit click when disabled', async () => {
    const wrapper = mount(ButtonPrimary, {
      props: { disabled: true }
    })
    await wrapper.trigger('click')
    expect(wrapper.emitted('click')).toBeFalsy()
  })

  it('applies correct variant classes', () => {
    const wrapper = mount(ButtonPrimary, {
      props: { variant: 'secondary' }
    })
    expect(wrapper.classes()).toContain('btn-secondary')
  })
})
```

### Composition Function 测试
```typescript
// tests/composables/useApi.test.ts
import { describe, it, expect, vi } from 'vitest'
import { nextTick } from 'vue'
import { useApi } from '@/composables/useApi'

describe('useApi', () => {
  const mockApiCall = vi.fn()

  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('returns initial state correctly', () => {
    const { data, loading, error } = useApi()

    expect(data.value).toBeNull()
    expect(loading.value).toBe(false)
    expect(error.value).toBeNull()
  })

  it('handles successful API call', async () => {
    const { execute, data, loading, error } = useApi()
    const mockResult = { id: 1, name: 'Test' }

    mockApiCall.mockResolvedValue(mockResult)

    const result = await execute(mockApiCall)

    expect(result).toEqual(mockResult)
    expect(data.value).toEqual(mockResult)
    expect(loading.value).toBe(false)
    expect(error.value).toBeNull()
  })

  it('handles API call error', async () => {
    const { execute, data, loading, error } = useApi()
    const mockError = new Error('API Error')

    mockApiCall.mockRejectedValue(mockError)

    const result = await execute(mockApiCall)

    expect(result).toBeNull()
    expect(data.value).toBeNull()
    expect(loading.value).toBe(false)
    expect(error.value).toBe('API Error')
  })

  it('sets loading state during API call', async () => {
    const { execute, loading } = useApi()
    let resolvePromise: (value: any) => void

    mockApiCall.mockImplementation(() => new Promise(resolve => {
      resolvePromise = resolve
    }))

    const promise = execute(mockApiCall)
    await nextTick()

    expect(loading.value).toBe(true)

    resolvePromise!({ success: true })
    await promise

    expect(loading.value).toBe(false)
  })
})
```

## 性能优化

### 组件懒加载
```typescript
// router/routes/dashboard.ts
import { RouteRecordRaw } from 'vue-router'

const dashboardRoutes: RouteRecordRaw[] = [
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/views/Dashboard.vue'),
    children: [
      {
        path: 'analytics',
        name: 'Analytics',
        component: () => import(/* webpackChunkName: "analytics" */ '@/views/dashboard/Analytics.vue')
      },
      {
        path: 'reports',
        name: 'Reports',
        component: () => import(/* webpackChunkName: "reports" */ '@/views/dashboard/Reports.vue')
      },
      {
        path: 'settings',
        name: 'Settings',
        component: () => import(/* webpackChunkName: "settings" */ '@/views/dashboard/Settings.vue')
      }
    ]
  }
]
```

### 虚拟滚动
```vue
<!-- components/common/VirtualList.vue -->
<template>
  <div ref="container" class="virtual-list" @scroll="handleScroll">
    <div
      class="virtual-list__spacer"
      :style="{ height: totalHeight + 'px' }"
    />
    <div
      class="virtual-list__items"
      :style="{ transform: `translateY(${offset}px)` }"
    >
      <div
        v-for="(item, index) in visibleItems"
        :key="item.id"
        class="virtual-list__item"
        :style="{ height: itemHeight + 'px' }"
      >
        <slot :item="item" :index="startIndex + index" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'

interface VirtualListProps {
  items: any[]
  itemHeight: number
  containerHeight: number
}

const props = defineProps<VirtualListProps>()

const container = ref<HTMLElement>()
const scrollTop = ref(0)

const totalHeight = computed(() => props.items.length * props.itemHeight)

const visibleCount = computed(() =>
  Math.ceil(props.containerHeight / props.itemHeight) + 2
)

const startIndex = computed(() =>
  Math.floor(scrollTop.value / props.itemHeight)
)

const offset = computed(() => startIndex.value * props.itemHeight)

const visibleItems = computed(() =>
  props.items.slice(startIndex.value, startIndex.value + visibleCount.value)
)

const handleScroll = (event: Event) => {
  const target = event.target as HTMLElement
  scrollTop.value = target.scrollTop
}
</script>

<style scoped>
.virtual-list {
  @apply overflow-auto;
  height: v-bind('containerHeight + "px"');
}

.virtual-list__spacer {
  @apply pointer-events-none;
}

.virtual-list__items {
  @apply relative;
}
</style>
```

### 图片懒加载
```typescript
// composables/useLazyImage.ts
import { ref, onMounted, onUnmounted } from 'vue'

export function useLazyImage(src: string) {
  const imgRef = ref<HTMLImageElement>()
  const loaded = ref(false)
  const error = ref(false)

  const loadImage = () => {
    if (!imgRef.value) return

    const img = new Image()
    img.onload = () => {
      loaded.value = true
      if (imgRef.value) {
        imgRef.value.src = src
      }
    }
    img.onerror = () => {
      error.value = true
    }
    img.src = src
  }

  const observer = new IntersectionObserver(
    (entries) => {
      entries.forEach((entry) => {
        if (entry.isIntersecting) {
          loadImage()
          observer.unobserve(entry.target)
        }
      })
    },
    { threshold: 0.1 }
  )

  onMounted(() => {
    if (imgRef.value) {
      observer.observe(imgRef.value)
    }
  })

  onUnmounted(() => {
    observer.disconnect()
  })

  return {
    imgRef,
    loaded,
    error
  }
}
```

这个前端技能提供了完整的Vue 3 + Composition API开发规范，涵盖了从组件设计到性能优化的各个方面。需要配合后端、数据库等其他技能一起使用。