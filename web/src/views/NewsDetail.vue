<template>
  <div class="news-detail-container">
    <div v-if="loading" class="loading-container">
      <a-spin size="large" />
    </div>
    
    <a-empty v-else-if="!news" description="News not found" />
    
    <div v-else class="news-content-wrapper">
      <a-button type="link" @click="$router.go(-1)" style="padding-left: 0; margin-bottom: 16px;">
        &larr; Back to List
      </a-button>
      
      <div style="display: flex; justify-content: space-between; align-items: flex-start;">
        <div>
          <h1 class="news-title">{{ news.title }}</h1>
          <div class="news-meta">
            <span v-if="news.feed" class="news-source">Source: {{ news.feed.name }}</span>
            <span class="news-date">{{ formatDate(news.published_at) }}</span>
          </div>
        </div>
        <div v-if="!news.analysis">
          <a-button type="dashed" :loading="analyzing" @click="handleAnalyze">
            AI Analysis
          </a-button>
        </div>
      </div>
      
      <a-divider />
      
      <!-- AI Analysis Section -->
      <a-alert
        v-if="news.analysis"
        message="🤖 AI Analysis"
        type="info"
        show-icon
        style="margin-bottom: 24px;"
      >
        <template #description>
          <div style="margin-top: 8px;">
            <p><strong>Summary:</strong> {{ news.analysis.summary }}</p>
            <div style="margin-top: 8px;">
              <a-tag v-if="news.analysis.sentiment" :color="getSentimentColor(news.analysis.sentiment)">
                {{ news.analysis.sentiment }}
              </a-tag>
              <a-tag v-if="news.analysis.category" color="cyan">
                {{ news.analysis.category }}
              </a-tag>
              <span v-if="news.analysis.keywords">
                <a-tag v-for="k in parseKeywords(news.analysis.keywords)" :key="k">{{ k }}</a-tag>
              </span>
            </div>
          </div>
        </template>
      </a-alert>

      
      
      <div class="news-body" v-html="news.content"></div>
      
      <div style="margin-top: 32px; text-align: center;">
        <a-button type="primary" :href="news.link" target="_blank">
          View Original Article <link-outlined />
        </a-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import { useRoute } from 'vue-router';
import { message } from 'ant-design-vue';
import { LinkOutlined } from '@ant-design/icons-vue';
import { getNewsDetail, analyzeNews } from '../api';

const route = useRoute();
const news = ref(null);
const loading = ref(true);
const analyzing = ref(false);

const loadNewsDetail = async () => {
  loading.value = true;
  const id = route.params.id;
  if (!id) {
    message.error('Invalid News ID');
    loading.value = false;
    return;
  }
  
  try {
    const res = await getNewsDetail(id);
    // Adjust based on your API response structure. 
    // Assuming backend returns { code: 200, data: { ...newsObj... } }
    // API interceptor returns res.data
    news.value = res.data || res; 
  } catch (error) {
    message.error('Failed to load news detail');
    console.error(error);
  } finally {
    loading.value = false;
  }
};

const handleAnalyze = async () => {
  if (!news.value) return;
  analyzing.value = true;
  try {
    await analyzeNews(news.value.id);
    message.success('Analysis task started. Reloading in a moment...');
    setTimeout(loadNewsDetail, 2000);
  } catch (error) {
    message.error('Failed to trigger analysis');
  } finally {
    analyzing.value = false;
  }
};

const formatDate = (dateStr) => {
  if (!dateStr) return '';
  return new Date(dateStr).toLocaleString();
};

const getSentimentColor = (sentiment) => {
  if (!sentiment) return 'default';
  const s = sentiment.toLowerCase();
  if (s === 'positive') return 'green';
  if (s === 'negative') return 'red';
  return 'orange';
};

const parseKeywords = (jsonStr) => {
  try {
    return JSON.parse(jsonStr);
  } catch (e) {
    return [];
  }
};

onMounted(() => {
  loadNewsDetail();
});
</script>

<style scoped>
.news-detail-container {
  max-width: 800px;
  margin: 0 auto;
  padding: 24px;
  background: #fff;
  min-height: 100vh;
}

.loading-container {
  text-align: center;
  padding: 100px 0;
}

.news-title {
  font-size: 28px;
  font-weight: bold;
  margin-bottom: 16px;
  color: #333;
}

.news-meta {
  color: #888;
  font-size: 14px;
  margin-bottom: 16px;
}

.news-source {
  margin-right: 16px;
  font-weight: 500;
}

.news-body {
  font-size: 16px;
  line-height: 1.8;
  color: #333;
  overflow-wrap: break-word;
}

.news-body :deep(img) {
  max-width: 100%;
  height: auto;
  margin: 16px 0;
}

.news-body :deep(p) {
  margin-bottom: 16px;
}
</style>
