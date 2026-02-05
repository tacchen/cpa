<template>
  <div class="login-container">
    <a-card class="login-card" :title="isLogin ? 'Login' : 'Register'">
      <a-form :model="formState" @finish="handleSubmit">
        <a-form-item
          name="username"
          :rules="[{ required: true, message: 'Please input your username!' }]"
        >
          <a-input v-model:value="formState.username" placeholder="Username" />
        </a-form-item>

        <a-form-item
          name="password"
          :rules="[{ required: true, message: 'Please input your password!' }]"
        >
          <a-input-password v-model:value="formState.password" placeholder="Password" />
        </a-form-item>

        <a-form-item>
          <a-button type="primary" html-type="submit" block :loading="loading">
            {{ isLogin ? 'Login' : 'Register' }}
          </a-button>
        </a-form-item>
      </a-form>
      
      <div class="toggle-mode">
        <a @click="toggleMode">
          {{ isLogin ? 'No account? Register now' : 'Have an account? Login now' }}
        </a>
      </div>
    </a-card>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue';
import { useRouter } from 'vue-router';
import { message } from 'ant-design-vue';
import { login, register } from '../api';
import { useAuthStore } from '../stores/auth';

const router = useRouter();
const authStore = useAuthStore();

const isLogin = ref(true);
const loading = ref(false);

const formState = reactive({
  username: '',
  password: '',
});

const toggleMode = () => {
  isLogin.value = !isLogin.value;
  formState.username = '';
  formState.password = '';
};

const handleSubmit = async (values) => {
  loading.value = true;
  try {
    if (isLogin.value) {
      const res = await login(values);
      // Backend returns { code: 200, data: { token: '...' }, message: '...' }
      // But my api interceptor returns response.data
      // So res is { code: 200, data: { token: '...' }, message: '...' }
      
      if (res.code === 200) {
        authStore.setToken(res.data.token);
        authStore.setUser({ username: values.username }); // Backend doesn't return user info yet, store username for now
        message.success('Login successful');
        router.push('/');
      } else {
        message.error(res.message || 'Login failed');
      }
    } else {
      const res = await register(values);
      if (res.code === 200) {
        message.success('Registration successful, please login');
        isLogin.value = true;
      } else {
        message.error(res.message || 'Registration failed');
      }
    }
  } catch (error) {
    console.error(error);
    message.error(error.response?.data?.message || 'Operation failed');
  } finally {
    loading.value = false;
  }
};
</script>

<style scoped>
.login-container {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100vh;
  background-color: #f0f2f5;
}

.login-card {
  width: 400px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.toggle-mode {
  text-align: center;
  margin-top: 16px;
}
</style>
