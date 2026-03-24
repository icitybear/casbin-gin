<template>
  <div>
    <div style="margin-bottom: 16px;">
      <t-button theme="primary" @click="handleAdd">新增路由</t-button>
    </div>

    <t-table :data="list" :columns="columns" :loading="loading" row-key="r_id" bordered>
      <template #operation="{ row }">
        <t-space>
          <t-link theme="primary" @click="handleEdit(row)">编辑</t-link>
          <t-link theme="danger" @click="handleDelete(row)">删除</t-link>
        </t-space>
      </template>
    </t-table>

    <t-dialog
      v-model:visible="dialogVisible"
      :header="isEdit ? '编辑路由' : '新增路由'"
      :confirm-btn="{ content: '确定', loading: submitting, disabled: submitting }"
      @confirm="handleSubmit"
      @close="dialogVisible = false"
    >
      <t-form ref="formRef" :data="formData" :rules="formRules" label-width="100px">
        <t-form-item label="路由名称" name="r_name">
          <t-input v-model="formData.r_name" placeholder="请输入路由名称" />
        </t-form-item>
        <t-form-item label="URI" name="r_uri">
          <t-input v-model="formData.r_uri" placeholder="请输入URI" />
        </t-form-item>
        <t-form-item label="请求方法" name="r_method">
          <t-select v-model="formData.r_method" placeholder="请选择请求方法">
            <t-option value="GET" label="GET" />
            <t-option value="POST" label="POST" />
            <t-option value="PUT" label="PUT" />
            <t-option value="DELETE" label="DELETE" />
          </t-select>
        </t-form-item>
        <t-form-item label="状态" name="r_status">
          <t-select v-model="formData.r_status" placeholder="请选择状态">
            <t-option :value="1" label="启用" />
            <t-option :value="0" label="禁用" />
          </t-select>
        </t-form-item>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted, reactive } from 'vue'
import { MessagePlugin, DialogPlugin } from 'tdesign-vue-next'
import { getRouters, createRouter, updateRouter, deleteRouter } from '../api/router'

const list = ref([])
const loading = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const editingId = ref(null)
const formRef = ref(null)

const formData = reactive({
  r_name: '',
  r_uri: '',
  r_method: '',
  r_status: 1,
})

const formRules = {
  r_name: [{ required: true, message: '请输入路由名称', trigger: 'blur' }],
  r_uri: [{ required: true, message: '请输入URI', trigger: 'blur' }],
  r_method: [{ required: true, message: '请选择请求方法', trigger: 'change' }],
}

const columns = [
  { colKey: 'r_name', title: '路由名称' },
  { colKey: 'r_uri', title: 'URI' },
  { colKey: 'r_method', title: '请求方法' },
  { colKey: 'r_status', title: '状态', cell: (h, { row }) => (row.r_status === 1 ? '启用' : '禁用') },
  { colKey: 'operation', title: '操作', width: 160 },
]

async function fetchList() {
  loading.value = true
  try {
    const res = await getRouters()
    list.value = res.data || []
  } finally {
    loading.value = false
  }
}

function resetForm() {
  formData.r_name = ''
  formData.r_uri = ''
  formData.r_method = ''
  formData.r_status = 1
}

function handleAdd() {
  isEdit.value = false
  editingId.value = null
  resetForm()
  dialogVisible.value = true
}

function handleEdit(row) {
  isEdit.value = true
  editingId.value = row.r_id
  formData.r_name = row.r_name
  formData.r_uri = row.r_uri
  formData.r_method = row.r_method
  formData.r_status = row.r_status
  dialogVisible.value = true
}

function handleDelete(row) {
  const confirmDialog = DialogPlugin.confirm({
    header: '确认删除',
    body: `确定要删除路由「${row.r_name}」吗？`,
    onConfirm: async () => {
      try {
        await deleteRouter(row.r_id)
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
      await updateRouter(editingId.value, data)
      MessagePlugin.success('更新成功')
    } else {
      await createRouter(data)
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
