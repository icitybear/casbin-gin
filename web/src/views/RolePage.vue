<template>
  <div>
    <div style="margin-bottom: 16px;">
      <t-button theme="primary" @click="handleAdd">新增角色</t-button>
    </div>

    <t-table :data="list" :columns="columns" :loading="loading" row-key="role_id" bordered>
      <template #operation="{ row }">
        <t-space>
          <t-link theme="primary" @click="handleEdit(row)">编辑</t-link>
          <t-link theme="danger" @click="handleDelete(row)">删除</t-link>
        </t-space>
      </template>
    </t-table>

    <t-dialog
      v-model:visible="dialogVisible"
      :header="isEdit ? '编辑角色' : '新增角色'"
      :confirm-btn="{ content: '确定', loading: submitting, disabled: submitting }"
      @confirm="handleSubmit"
      @close="dialogVisible = false"
    >
      <t-form ref="formRef" :data="formData" :rules="formRules" label-width="100px">
        <t-form-item label="角色名称" name="role_name">
          <t-input v-model="formData.role_name" placeholder="请输入角色名称" />
        </t-form-item>
        <t-form-item label="父角色ID" name="role_pid">
          <t-input-number v-model="formData.role_pid" placeholder="请输入父角色ID" :min="0" theme="normal" style="width: 100%;" />
        </t-form-item>
        <t-form-item label="备注" name="role_comment">
          <t-input v-model="formData.role_comment" placeholder="请输入备注" />
        </t-form-item>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted, reactive } from 'vue'
import { MessagePlugin, DialogPlugin } from 'tdesign-vue-next'
import { getRoles, createRole, updateRole, deleteRole } from '../api/role'

const list = ref([])
const loading = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const editingId = ref(null)
const formRef = ref(null)

const formData = reactive({
  role_name: '',
  role_pid: 0,
  role_comment: '',
})

const formRules = {
  role_name: [{ required: true, message: '请输入角色名称', trigger: 'blur' }],
}

const columns = [
  { colKey: 'role_name', title: '角色名称' },
  { colKey: 'role_pid', title: '父角色ID' },
  { colKey: 'role_comment', title: '备注' },
  { colKey: 'operation', title: '操作', width: 160 },
]

async function fetchList() {
  loading.value = true
  try {
    const res = await getRoles()
    list.value = res.data || []
  } finally {
    loading.value = false
  }
}

function resetForm() {
  formData.role_name = ''
  formData.role_pid = 0
  formData.role_comment = ''
}

function handleAdd() {
  isEdit.value = false
  editingId.value = null
  resetForm()
  dialogVisible.value = true
}

function handleEdit(row) {
  isEdit.value = true
  editingId.value = row.role_id
  formData.role_name = row.role_name
  formData.role_pid = row.role_pid
  formData.role_comment = row.role_comment
  dialogVisible.value = true
}

function handleDelete(row) {
  const confirmDialog = DialogPlugin.confirm({
    header: '确认删除',
    body: `确定要删除角色「${row.role_name}」吗？`,
    onConfirm: async () => {
      try {
        await deleteRole(row.role_id)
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
      await updateRole(editingId.value, data)
      MessagePlugin.success('更新成功')
    } else {
      await createRole(data)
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
