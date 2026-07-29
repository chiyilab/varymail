import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { userApi } from '@/api/user'

export const useUserStore = defineStore('user', () => {
  const users = ref([])
  const total = ref(0)
  const loading = ref(false)
  const stats = ref({
    total_users: 0,
    active_users: 0,
    inactive_users: 0,
    admin_count: 0,
  })

  const pagination = ref({ page: 1, page_size: 10 })
  const searchQuery = ref('')
  const statusFilter = ref('')

  const hasUsers = computed(() => users.value.length > 0)

  async function fetchUsers() {
    loading.value = true
    try {
      const res = await userApi.getUsers({
        page: pagination.value.page,
        page_size: pagination.value.page_size,
        search: searchQuery.value || undefined,
        status: statusFilter.value || undefined,
      })
      users.value = res.data.list || []
      total.value = res.data.total || 0
    } catch (e) {
      console.error('Failed to fetch users:', e)
      users.value = []
      total.value = 0
    } finally {
      loading.value = false
    }
  }

  async function fetchStats() {
    try {
      const res = await userApi.getStats()
      stats.value = res.data
    } catch (e) {
      console.error('Failed to fetch stats:', e)
    }
  }

  async function createUser(data) {
    await userApi.createUser(data)
    await fetchUsers()
    await fetchStats()
  }

  async function updateUser(id, data) {
    await userApi.updateUser(id, data)
    await fetchUsers()
  }

  async function deleteUser(id) {
    await userApi.deleteUser(id)
    await fetchUsers()
    await fetchStats()
  }

  function setPage(page) {
    pagination.value.page = page
    fetchUsers()
  }

  function setSearch(query) {
    searchQuery.value = query
    pagination.value.page = 1
    fetchUsers()
  }

  function setStatusFilter(status) {
    statusFilter.value = status
    pagination.value.page = 1
    fetchUsers()
  }

  return {
    users, total, loading, stats, pagination, searchQuery, statusFilter, hasUsers,
    fetchUsers, fetchStats, createUser, updateUser, deleteUser,
    setPage, setSearch, setStatusFilter,
  }
})
