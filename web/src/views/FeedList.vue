<template>
  <div>
    <div style="margin-bottom: 16px; display: flex; justify-content: space-between; align-items: center;">
      <h2>RSS Subscription Sources</h2>
      <a-space>
        <a-button @click="handleRefresh" :loading="refreshing">Refresh All Feeds</a-button>
        <a-button type="primary" @click="showModal">Add Feed</a-button>
      </a-space>
    </div>

    <a-table :columns="columns" :data-source="feeds" :loading="loading" row-key="id">
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'is_active'">
          <a-tag :color="record.is_active ? 'green' : 'red'">
            {{ record.is_active ? 'Active' : 'Inactive' }}
          </a-tag>
        </template>
        <template v-else-if="column.key === 'last_fetched_at'">
          <span v-if="record.last_fetched_at">{{ formatDate(record.last_fetched_at) }}</span>
          <span v-else style="color: #ccc;">Never</span>
        </template>
        <template v-else-if="column.key === 'url'">
          <a :href="record.url" target="_blank">{{ record.url }}</a>
        </template>
        <template v-else-if="column.key === 'action'">
          <a-space>
            <a-button size="small" @click="handleEdit(record)">Edit</a-button>
            <a-popconfirm title="Are you sure delete this feed?" @confirm="handleDelete(record.id)">
              <a-button size="small" danger>Delete</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </template>
    </a-table>

    <a-modal v-model:visible="visible" :title="isEdit ? 'Edit RSS Feed' : 'Add RSS Feed'" @ok="handleOk" :confirmLoading="submitting">
      <a-form :model="formState" layout="vertical">
        <a-form-item label="Name" required>
          <a-input v-model:value="formState.name" placeholder="e.g. TechCrunch" />
        </a-form-item>
        <a-form-item label="URL" required>
          <a-input v-model:value="formState.url" placeholder="https://techcrunch.com/feed/" />
        </a-form-item>
        <a-form-item label="Active">
          <a-switch v-model:checked="formState.is_active" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, onMounted, reactive } from 'vue';
import { message } from 'ant-design-vue';
import { getFeeds, createFeed, updateFeed, deleteFeed, refreshFeeds } from '../api';

const feeds = ref([]);
const loading = ref(false);
const refreshing = ref(false);
const visible = ref(false);
const submitting = ref(false);
const isEdit = ref(false);
const currentId = ref(null);

const formState = reactive({
  name: '',
  url: '',
  is_active: true,
});

const columns = [
  { title: 'ID', dataIndex: 'id', key: 'id', width: 60 },
  { title: 'Name', dataIndex: 'name', key: 'name', width: 200 },
  { title: 'URL', dataIndex: 'url', key: 'url', ellipsis: true },
  { title: 'Last Fetched', dataIndex: 'last_fetched_at', key: 'last_fetched_at', width: 200 },
  { title: 'Status', dataIndex: 'is_active', key: 'is_active', width: 100 },
  { title: 'Action', key: 'action', width: 150 },
];

const loadFeeds = async () => {
  loading.value = true;
  try {
    const res = await getFeeds();
    feeds.value = res.data || [];
  } catch (error) {
    message.error('Failed to load feeds');
    console.error(error);
  } finally {
    loading.value = false;
  }
};

const formatDate = (dateStr) => {
  return new Date(dateStr).toLocaleString();
};

const handleRefresh = async () => {
  refreshing.value = true;
  try {
    await refreshFeeds();
    message.success('Feed refresh triggered in background');
    // Reload feeds after a short delay to see update times
    setTimeout(loadFeeds, 2000);
  } catch (error) {
    message.error('Failed to trigger refresh');
  } finally {
    refreshing.value = false;
  }
};

const showModal = () => {
  isEdit.value = false;
  currentId.value = null;
  formState.name = '';
  formState.url = '';
  formState.is_active = true;
  visible.value = true;
};

const handleEdit = (record) => {
  isEdit.value = true;
  currentId.value = record.id;
  formState.name = record.name;
  formState.url = record.url;
  formState.is_active = record.is_active;
  visible.value = true;
};

const handleDelete = async (id) => {
  try {
    await deleteFeed(id);
    message.success('Feed deleted successfully');
    loadFeeds();
  } catch (error) {
    message.error('Failed to delete feed');
  }
};

const handleOk = async () => {
  if (!formState.name || !formState.url) {
    message.warning('Please fill in all fields');
    return;
  }
  submitting.value = true;
  try {
    if (isEdit.value) {
      await updateFeed(currentId.value, formState);
      message.success('Feed updated successfully');
    } else {
      await createFeed(formState);
      message.success('Feed added successfully');
    }
    visible.value = false;
    loadFeeds();
  } catch (error) {
    message.error('Failed to save feed');
  } finally {
    submitting.value = false;
  }
};

onMounted(() => {
  loadFeeds();
});
</script>
