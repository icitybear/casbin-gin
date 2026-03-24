import request from './request'

export const getRoles = () => request.get('/api/roles')

export const createRole = (data) => request.post('/api/roles', data)

export const updateRole = (id, data) => request.put(`/api/roles/${id}`, data)

export const deleteRole = (id) => request.delete(`/api/roles/${id}`)
