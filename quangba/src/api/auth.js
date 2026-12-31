import { request } from './http'

export const login = (username, password) => request('POST', '/auth/login', { body: { username, password } })
export const logout = () => request('POST', '/auth/logout', { body: {} })
export const me = () => request('GET', '/auth/me')
export const myAccess = () => request('GET', '/access/me')
