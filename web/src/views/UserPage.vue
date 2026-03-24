<template>
  <div>
    <div style="margin-bottom: 16px;">
      <t-button theme="primary" @click="handleAdd">新增用户</t-button>
    </div>

    <t-table :data="list" :columns="columns" :loading="loading" row-key="user_id" bordered>
      <template #operation="{ row }">
        <t-space>
          <t-link theme="primary" @click="handleEdit(row)">编辑</t-link>
          <t-link theme="danger" @click="handleDelete(row)">删除</t-link>
        </t-space>
      </template>
    </t-table>

    <t-dialog
      v-model:visible="dialogVisible"
      :header="isEdit ? '编辑用户' : '新增用户'"
      :confirm-btn="{ content: '确定', loading: submitting, disabled: submitting }"
      @confirm="handleSubmit"
      @close="dialogVisible = false"
    >
      <t-form ref="formRef" :data="formData" :rules="formRules" label-width="100px">
        <t-form-item label="用户名" name="user_name">
          <t-input v-model="formData.user_name" placeholder="请输入用户名" />
        </t-form-item>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted, reactive } from 'vue'
import { MessagePlugin, DialogPlugin } from 'tdesign-vue-next'
import { getUsers, createUser, updateUser, deleteUser } from '../api/user'

const list = ref([])
const loading = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const editingId = ref(null)
const formRef = ref(null)

const formData = reactive({
  user_name: '',
})

const formRules = {
  user_name: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
}

const columns = [
  { colKey: 'user_id', title: '用户ID' },
  { colKey: 'user_name', title: '用户名' },
  { colKey: 'operation', title: '操作', width: 160 },
]

async function fetchList() {
  loading.value = true
  try {
    const res = await getUsers()
    list.value = res.data || []
  } finally {
    loading.value = false
  }
}

function resetForm() {
  formData.user_name = ''
}

function handleAdd() {
  isEdit.value = false
  editingId.value = null
  resetForm()
  dialogVisible.value = true
}

function handleEdit(row) {
  isEdit.value = true
  editingId.value = row.user_id
  formData.user_name = row.user_name
  dialogVisible.value = true
}

function handleDelete(row) {
  const confirmDialog = DialogPlugin.confirm({
    header: '确认删除',
    body: `确定要删除用户「${row.user_name}」吗？`,
    onConfirm: async () => {
      try {
        await deleteUser(row.user_id)
        MessagePlugin.success('删除成功')
        await fetchList()
      } finally {
        confirmDialog.destroy()
      }
    },
  })
}

async function handleSubmit() {
  const valid = await formRef.value?.validate()
  if (valid !== true) return

  submitting.value = true
  try {
    const data = { ...formData }
    if (isEdit.value) {
      await updateUser(editingId.value, data)
      MessagePlugin.success('更新成功')
    } else {
      await createUser(data)
      MessagePlugin.success('创建成功')
    }
    dialogVisible.value = false
    await fetchList()
  } finally {
    submitting.value = false
  }
}

onMounted(fetchList)
</script>
