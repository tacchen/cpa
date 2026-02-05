import axios from 'axios';

const api = axios.create({
  baseURL: '/api/v1',
  timeout: 10000,
});

// Request interceptor
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Response interceptor
api.interceptors.response.use(
  (response) => {
    return response.data; // Return data directly for cleaner usage
  },
  (error) => {
    if (error.response && error.response.status === 401) {
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

// Auth
export const login = (data) => api.post('/auth/login', data);
export const register = (data) => api.post('/auth/register', data);

// Feeds
export const getFeeds = () => api.get('/feeds');
export const createFeed = (data) => api.post('/feeds', data);
export const updateFeed = (id, data) => api.put(`/feeds/${id}`, data);
export const deleteFeed = (id) => api.delete(`/feeds/${id}`);
export const refreshFeeds = () => api.post('/feeds/refresh');

// News
export const getNews = (params) => api.get('/news', { params });
export const getNewsDetail = (id) => api.get(`/news/${id}`);
export const analyzeNews = (id) => api.post(`/news/${id}/analyze`);
export const deleteNews = (id) => api.delete(`/news/${id}`);

export default api;
