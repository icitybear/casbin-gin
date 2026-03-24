import request from './request'

export const getRoleRouters = (roleId) => request.get(`/api/router-roles/${roleId}`)

export const assignRouterRole = (data) => request.post('/api/router-roles', data)

export const removeRouterRole = (data) => request.delete('/api/router-roles', { data })
