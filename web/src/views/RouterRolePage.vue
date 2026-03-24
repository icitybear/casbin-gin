<template>
  <div>
    <div style="margin-bottom: 16px;">
      <t-select
        v-model="selectedRoleId"
        placeholder="请选择角色"
        :loading="rolesLoading"
        style="width: 300px; margin-right: 16px;"
        @change="handleSelectRole"
      >
        <t-option
          v-for="role in roleList"
          :key="role.role_id"
          :value="role.role_id"
          :label="role.role_name"
        />
      </t-select>
      <t-button theme="primary" :disabled="!selectedRoleId" @click="handleAssign">分配路由</t-button>
    </div>

    <t-table :data="assignedList" :columns="columns" :loading="loading" row-key="id" bordered>
      <template #operation="{ row }">
        <t-link theme="danger" @click="handleRemove(row)">移除</t-link>
      </template>
    </t-table>

    <t-dialog
      v-model:visible="dialogVisible"
      header="分配路由"
      :confirm-btn="{ content: '确定', loading: submitting, disabled: submitting || !selectedRouterId }"
      @confirm="confirmAssign"
      @close="dialogVisible = false"
    >
      <t-select
        v-model="selectedRouterId"
        placeholder="请选择路由"
        :loading="routersLoading"
        style="width: 100%;"
      >
        <t-option
          v-for="r in availableRouters"
          :key="r.r_id"
          :value="r.r_id"
          :label="`${r.r_name} (${r.r_method} ${r.r_uri})`"
        />
      </t-select>
    </t-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { MessagePlugin, DialogPlugin } from 'tdesign-vue-next'
import { getRoles } from '../api/role'
import { getRouters } from '../api/router'
import { getRoleRouters, assignRouterRole, removeRouterRole } from '../api/routerRole'

const roleList = ref([])
const rolesLoading = ref(false)
const selectedRoleId = ref(null)
const assignedList = ref([])
const loading = ref(false)
const dialogVisible = ref(false)
const availableRouters = ref([])
const routersLoading = ref(false)
const selectedRouterId = ref(null)
const submitting = ref(false)

const columns = [
  { colKey: 'r_id', title: '路由ID' },
  { colKey: 'r_name', title: '路由名称' },
  { colKey: 'r_uri', title: 'URI' },
  { colKey: 'r_method', title: '请求方法' },
  { colKey: 'operation', title: '操作', width: 120 },
]

async function fetchRoles() {
  rolesLoading.value = true
  try {
    const res = await getRoles()
    roleList.value = res.data || []
  } finally {
    rolesLoading.value = false
  }
}

async function fetchAssignedRouters() {
  if (!selectedRoleId.value) return
  loading.value = true
  try {
    const res = await getRoleRouters(selectedRoleId.value)
    assignedList.value = res.data || []
  } finally {
    loading.value = false
  }
}

function handleSelectRole(roleId) {
  selectedRoleId.value = roleId
  fetchAssignedRouters()
}

async function handleAssign() {
  dialogVisible.value = true
  selectedRouterId.value = null
  routersLoading.value = true
  try {
    const res = await getRouters()
    availableRouters.value = res.data || []
  } finally {
    routersLoading.value = false
  }
}

async function confirmAssign() {
  if (!selectedRouterId.value) return
  submitting.value = true
  try {
    await assignRouterRole({ router_id: selectedRouterId.value, role_id: selectedRoleId.value })
    MessagePlugin.success('分配成功')
    dialogVisible.value = false
    await fetchAssignedRouters()
  } finally {
    submitting.value = false
  }
}

function handleRemove(row) {
  const confirmDialog = DialogPlugin.confirm({
    header: '确认移除',
    body: `确定要移除路由「${row.r_name || row.r_id}」吗？`,
    onConfirm: async () => {
      try {
        await removeRouterRole({ router_id: row.r_id, role_id: selectedRoleId.value })
        MessagePlugin.success('移除成功')
        await fetchAssignedRouters()
      } finally {
        confirmDialog.destroy()
      }
    },
  })
}

onMounted(fetchRoles)
</script>
