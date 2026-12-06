import { test } from 'node:test'
import assert from 'node:assert/strict'
import { defineModule, collectPages, canEnter } from '../../src/starter/modules/registry.js'
const page = { name: 'StarterWidgets', path: 'widgets', title: '组件', icon: 'Box', entry: 'dataAccessible', component: () => {} }
const module = { id: 'widgets', pages: [page] }
test('reject duplicate registrations and unsafe declarations', () => {
  assert.throws(() => collectPages([module, module]))
  for (const value of [{ path: '../x' }, { entry: 'admin' }, { icon: 'Unknown' }, { component: '/remote.vue' }]) assert.throws(() => defineModule({ ...module, pages: [{ ...page, ...value }] }))
})
test('read, create, manager and enabled configuration remain independent', () => {
  for (const readScope of ['none', 'own', 'tenant']) for (const writeScope of ['none', 'own', 'tenant']) {
    const context = { memberships: [{ tenantId: 'a', readScope, writeScope }], capabilities: { enabledModules: ['widgets'], managedTenants: ['b'] } }
    assert.equal(canEnter({ ...page, module: 'widgets' }, context, 'a'), readScope !== 'none' || writeScope !== 'none')
    assert.equal(canEnter({ ...page, module: 'widgets', entry: 'dataReadable' }, context, 'a'), readScope !== 'none')
    assert.equal(canEnter({ ...page, module: 'widgets', entry: 'manager' }, context, 'a'), false)
    assert.equal(canEnter({ ...page, module: 'widgets', entry: 'manager' }, context, 'b'), true)
    context.capabilities.enabledModules = []; assert.equal(canEnter({ ...page, module: 'widgets' }, context, 'a'), false)
  }
})
