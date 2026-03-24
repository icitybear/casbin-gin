import request from './request'

export const getUserRoles = (userId) => request.get(`/api/user-roles/${userId}`)

export const assignUserRole = (data) => request.post('/api/user-roles', data)

export const removeUserRole = (data) => request.delete('/api/user-roles', { data })
