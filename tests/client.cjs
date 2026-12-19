const assert = require('node:assert/strict')
const { Configuration, LeaseApi } = require('../generated/typescript-fetch/dist')
const client = new LeaseApi(new Configuration({
  basePath: 'https://example.invalid',
  accessToken: 'test',
  fetchApi: async (url, init) => {
    assert.equal(url, 'https://example.invalid/api/youpin/bff/new/commodity/v1/commodity/list/zeroCDLease')
    assert.equal(init.method, 'POST')
    assert.equal(init.headers.Authorization, 'Bearer test')
    assert.deepEqual(JSON.parse(init.body), { pageIndex: 1, pageSize: 20, Sessionid: 'demo' })
    return Response.json({ code: 9004001, data: null })
  }
}))
client.listZeroCDListings({ listingQuery: { pageIndex: 1, pageSize: 20, sessionid: 'demo' } })
  .then(page => {
    assert.equal(page.code, 9004001)
    assert.ok(page.data == null)
  }).catch(error => { console.error(error); process.exitCode = 1 })
