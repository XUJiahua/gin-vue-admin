import { test } from 'node:test'
import assert from 'node:assert/strict'
import { defineModule, collectPages, canEnter, navigationPages } from '../../src/starter/modules/registry.js'
const page = { name: 'StarterWidgets', path: 'widgets', title: '组件', icon: 'Box', entry: 'dataAccessible', component: () => {} }
const module = { id: 'widgets', pages: [page] }
test('reject duplicate registrations and unsafe declarations', () => {
  assert.throws(() => collectPages([module, module]))
  for (const value of [{ path: '../x' }, { entry: 'admin' }, { icon: 'Unknown' }, { component: '/remote.vue' }]) assert.throws(() => defineModule({ ...module, pages: [{ ...page, ...value }] }))
})
test('navigation uses final effective actions, never membership or manager hints', () => {
  for (const readScope of ['none', 'own', 'tenant']) for (const createScope of ['none', 'own']) {
    const actions = { ...(readScope === 'none' ? {} : { read: readScope }), ...(createScope === 'none' ? {} : { create: createScope }) }
    const context = { memberships: [{ tenantId: 'a', readScope: 'tenant', writeScope: 'tenant' }], capabilities: { enabledModules: ['widgets'], managedTenants: ['a'], namespaces: [{ namespace: { id: 'tenant:a', kind: 'tenant', tenantId: 'a' }, actions: { widgets: actions } }] } }
    assert.equal(canEnter({ ...page, module: 'widgets' }, context, 'a'), readScope !== 'none' || createScope !== 'none')
    assert.equal(canEnter({ ...page, module: 'widgets', entry: 'dataReadable' }, context, 'a'), readScope !== 'none')
    assert.equal(canEnter({ ...page, module: 'widgets', entry: 'dataCreatable' }, context, 'a'), createScope !== 'none')
    assert.equal(canEnter({ ...page, module: 'widgets' }, context, 'b'), false)
    context.capabilities.enabledModules = []; assert.equal(canEnter({ ...page, module: 'widgets' }, context, 'a'), false)
  }
})
test('zero-data manager and platform without tenant retain independent management navigation', () => {
  const context = { memberships: [{ tenantId: 'a', readScope: 'none', writeScope: 'none' }], capabilities: { enabledModules: ['members', 'widgets', 'access'], namespaces: [{ namespace: { id: 'tenant:a', kind: 'tenant' }, actions: { members: { read: 'tenant' } } }, { namespace: { id: 'platform', kind: 'platform' }, actions: { accessplatform: { 'roles.read': 'platform' } } }] } }
  assert.equal(canEnter({ ...page, module: 'members', entry: 'manager' }, context, 'a'), true)
  assert.equal(canEnter({ ...page, module: 'widgets' }, context, 'a'), false)
  context.memberships = []
  assert.equal(canEnter({ ...page, module: 'access', entry: 'accessAdministration' }, context, ''), true)
  assert.equal(canEnter({ ...page, module: 'members', entry: 'manager' }, context, ''), false)
})

test('hidden detail routes retain explicit entry checks without becoming navigation links', () => {
 const details={...page,name:'StarterWidgetDetails',path:'widgets/:id',hidden:true,entry:'dataReadable'}
 const registered=collectPages([{...module,pages:[page,details]}])
 const context={memberships:[{tenantId:'a',readScope:'own',writeScope:'none'}],capabilities:{enabledModules:['widgets'],namespaces:[{namespace:{id:'tenant:a'},actions:{widgets:{read:'own'}}}]}}
 assert.equal(registered.length,2);assert.equal(navigationPages(registered,context,'a').length,1)
 assert.equal(canEnter(registered[1],context,'a'),true);assert.equal(canEnter(registered[1],context,'foreign'),false)
 assert.throws(()=>collectPages([{...module,pages:[details,{...details,name:'StarterOtherDetails',path:'widgets/:otherId'}]}]))
})
