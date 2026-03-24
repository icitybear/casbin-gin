<template>
  <div>
    <div style="margin-bottom: 16px;">
      <t-select
        v-model="selectedUserId"
        placeholder="请选择用户"
        :loading="usersLoading"
        style="width: 300px; margin-right: 16px;"
        @change="handleSelectUser"
      >
        <t-option
          v-for="user in userList"
          :key="user.user_id"
          :value="user.user_id"
          :label="user.user_name"
        />
      </t-select>
      <t-button theme="primary" :disabled="!selectedUserId" @click="handleAssign">分配角色</t-button>
    </div>

    <t-table :data="assignedList" :columns="columns" :loading="loading" row-key="id" bordered>
      <template #operation="{ row }">
        <t-link theme="danger" @click="handleRemove(row)">移除</t-link>
      </template>
    </t-table>

    <t-dialog
      v-model:visible="dialogVisible"
      header="分配角色"
      :confirm-btn="{ content: '确定', loading: submitting, disabled: submitting || !selectedRoleId }"
      @confirm="confirmAssign"
      @close="dialogVisible = false"
    >
      <t-select
        v-model="selectedRoleId"
        placeholder="请选择角色"
        :loading="rolesLoading"
        style="width: 100%;"
      >
        <t-option
          v-for="role in availableRoles"
          :key="role.role_id"
          :value="role.role_id"
          :label="role.role_name"
        />
      </t-select>
    </t-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { MessagePlugin, DialogPlugin } from 'tdesign-vue-next'
import { getUsers } from '../api/user'
import { getRoles } from '../api/role'
import { getUserRoles, assignUserRole, removeUserRole } from '../api/userRole'

const userList = ref([])
const usersLoading = ref(false)
const selectedUserId = ref(null)
const assignedList = ref([])
const loading = ref(false)
const dialogVisible = ref(false)
const availableRoles = ref([])
const rolesLoading = ref(false)
const selectedRoleId = ref(null)
const submitting = ref(false)

const columns = [
  { colKey: 'role_id', title: '角色ID' },
  { colKey: 'role_name', title: '角色名称' },
  { colKey: 'operation', title: '操作', width: 120 },
]

async function fetchUsers() {
  usersLoading.value = true
  try {
    const res = await getUsers()
    userList.value = res.data || []
  } finally {
    usersLoading.value = false
  }
}

async function fetchAssignedRoles() {
  if (!selectedUserId.value) return
  loading.value = true
  try {
    const res = await getUserRoles(selectedUserId.value)
    assignedList.value = res.data || []
  } finally {
    loading.value = false
  }
}

function handleSelectUser(userId) {
  selectedUserId.value = userId
  fetchAssignedRoles()
}

async function handleAssign() {
  dialogVisible.value = true
  selectedRoleId.value = null
  rolesLoading.value = true
  try {
    const res = await getRoles()
    availableRoles.value = res.data || []
  } finally {
    rolesLoading.value = false
  }
}

async function confirmAssign() {
  if (!selectedRoleId.value) return
  submitting.value = true
  try {
    await assignUserRole({ user_id: selectedUserId.value, role_id: selectedRoleId.value })
    MessagePlugin.success('分配成功')
    dialogVisible.value = false
    await fetchAssignedRoles()
  } finally {
    submitting.value = false
  }
}

function handleRemove(row) {
  const confirmDialog = DialogPlugin.confirm({
    header: '确认移除',
    body: `确定要移除角色「${row.role_name || row.role_id}」吗？`,
    onConfirm: async () => {
      try {
        await removeUserRole({ user_id: selectedUserId.value, role_id: row.role_id })
        MessagePlugin.success('移除成功')
        await fetchAssignedRoles()
      } finally {
        confirmDialog.destroy()
      }
    },
  })
}

onMounted(fetchUsers)
</script>
