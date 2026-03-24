import request from './request'

export const getRouters = () => request.get('/api/routers')

export const createRouter = (data) => request.post('/api/routers', data)

export const updateRouter = (id, data) => request.put(`/api/routers/${id}`, data)

export const deleteRouter = (id) => request.delete(`/api/routers/${id}`)
