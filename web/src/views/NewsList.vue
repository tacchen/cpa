<template>
  <div>
    <div style="margin-bottom: 16px; display: flex; justify-content: space-between; align-items: center;">
      <h2>Latest News</h2>
      <a-button type="primary" @click="loadNews" :loading="loading">Refresh</a-button>
    </div>

    <div v-if="loading && newsList.length === 0" style="text-align: center; padding: 50px;">
      <a-spin size="large" />
    </div>

    <a-empty v-else-if="newsList.length === 0" description="No news available" />

    <div v-else>
      <a-list item-layout="vertical" size="large" :data-source="newsList" :loading="loading">
        <template #renderItem="{ item }">
          <a-card style="margin-bottom: 16px;" hoverable>
            <template #title>
              <a :href="item.link" target="_blank" style="color: inherit;">{{ item.title }}</a>
            </template>
            <template #extra>
               <a-tag color="blue">{{ item.feed?.name || 'Unknown Source' }}</a-tag>
            </template>
            
            <div style="margin-bottom: 10px; color: #888; font-size: 12px;">
               <span>{{ formatDate(item.published_at) }}</span>
            </div>

            <div class="news-content" v-html="truncate(item.content, 300)"></div>
            
            <!-- Analysis Result Section -->
            <div v-if="item.analysis" style="margin-top: 16px; background: #f5f5f5; padding: 12px; border-radius: 4px;">
              <div style="margin-bottom: 8px;">
                <strong>AI Summary:</strong> {{ item.analysis.summary }}
              </div>
              <div>
                <a-tag v-if="item.analysis.sentiment" :color="getSentimentColor(item.analysis.sentiment)">
                  {{ item.analysis.sentiment }}
                </a-tag>
                <a-tag v-if="item.analysis.category" color="cyan">
                  {{ item.analysis.category }}
                </a-tag>
                <span v-if="item.analysis.keywords">
                  <a-tag v-for="k in parseKeywords(item.analysis.keywords)" :key="k">{{ k }}</a-tag>
                </span>
              </div>
            </div>

            <div style="margin-top: 16px; display: flex; justify-content: flex-end; align-items: center;">
               <a-space>
                 <a-popconfirm title="Are you sure delete this news?" @confirm="handleDelete(item.id)">
                   <a-button type="link" danger>Delete</a-button>
                 </a-popconfirm>
                 <a-button type="link" @click="goToDetail(item.id)">Read More</a-button>
               </a-space>
            </div>
          </a-card>
        </template>
      </a-list>
      
      <div style="text-align: center; margin-top: 16px;">
        <a-pagination 
          v-model:current="pagination.page" 
          v-model:pageSize="pagination.pageSize" 
          :total="pagination.total" 
          @change="loadNews" 
          show-size-changer
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, reactive } from 'vue';
import { useRouter } from 'vue-router';
import { message } from 'ant-design-vue';
import { getNews, deleteNews } from '../api';

const router = useRouter();
const newsList = ref([]);
const loading = ref(false);

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0,
});

const goToDetail = (id) => {
  router.push(`/news/${id}`);
};

const handleDelete = async (id) => {
  try {
    await deleteNews(id);
    message.success('News deleted successfully');
    loadNews();
  } catch (error) {
    message.error('Failed to delete news');
  }
};

const loadNews = async () => {
  loading.value = true;
  try {
    const res = await getNews({
      page: pagination.page,
      page_size: pagination.pageSize,
    });
    // Check if response structure matches { code, message, data: { list, total } }
    if (res.data && res.data.list) {
       newsList.value = res.data.list;
       pagination.total = res.data.total;
    } else if (Array.isArray(res.data)) {
       // Fallback if data is directly the array
       newsList.value = res.data;
    } else {
       console.warn('Unexpected API response structure:', res);
       newsList.value = [];
    }
  } catch (error) {
    message.error('Failed to load news');
    console.error(error);
  } finally {
    loading.value = false;
  }
};

const formatDate = (dateStr) => {
  if (!dateStr) return '-';
  return new Date(dateStr).toLocaleString();
};

const truncate = (str, n) => {
  if (!str) return '';
  const tmp = document.createElement("DIV");
  tmp.innerHTML = str;
  const plainText = tmp.textContent || tmp.innerText || "";
  return (plainText.length > n) ? plainText.substr(0, n - 1) + '...' : plainText;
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
  loadNews();
});
</script>

<style scoped>
.news-content {
  color: rgba(0, 0, 0, 0.65);
  line-height: 1.6;
}
</style>
