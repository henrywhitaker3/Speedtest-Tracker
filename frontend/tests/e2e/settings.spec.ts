import { expect, test } from '@playwright/test'
import { mockApi } from './fixtures'

test('shows configuration, notifications, and the settings actions', async ({ page }) => {
  await mockApi(page, {
    notifications: {
      body: [
        {
          kind: 'webhook',
          url: 'https://hooks.example.test/speedtest',
          phases: ['pre-run', 'post-run']
        }
      ]
    }
  })

  await page.goto('/settings')

  await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible()
  await expect(page.getByText('0 * * * *')).toBeVisible()
  await expect(page.getByText('123', { exact: true })).toBeVisible()
  await expect(page.getByText('https://hooks.example.test/speedtest')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Purge' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Restore', exact: true })).toBeVisible()

  await page.getByRole('link', { name: 'Dashboard' }).click()
  await expect(page).toHaveURL('/')
})

test('shows native settings only for the native provider', async ({ page }) => {
  const native = { ping_mode: 'icmp', test_mode: 'http', max_connections: 8 }
  await mockApi(page, { config: { body: { provider: 'ookla-native', native } } })

  await page.goto('/settings')

  for (const [label, value] of [['Ping mode', 'icmp'], ['Test mode', 'http'], ['Max connections', '8']]) {
    const setting = page.locator('div').filter({ has: page.locator('dt', { hasText: label }) }).filter({ has: page.locator('dd', { hasText: value }) })
    await expect(setting.last()).toBeVisible()
  }

  await mockApi(page, { config: { body: { provider: 'ookla-cli', native } } })
  await page.reload()

  await expect(page.getByText('Ping mode', { exact: true })).toHaveCount(0)
  await expect(page.getByText('Test mode', { exact: true })).toHaveCount(0)
  await expect(page.getByText('Max connections', { exact: true })).toHaveCount(0)
})

test('shows the configured protocol auto-fallback state', async ({ page }) => {
  for (const [value, expected] of [[true, 'Enabled'], [false, 'Disabled'], [undefined, '-']] as const) {
    await mockApi(page, { config: { body: { provider: 'ookla-native', native: { auto_fallback: value } } } })
    await page.goto('/settings')
    const setting = page.locator('div').filter({ has: page.getByText('Protocol auto-fallback', { exact: true }) }).filter({ has: page.locator('dd') }).last()
    await expect(setting.locator('dd')).toHaveText(expected)
  }
})

test('shows blocked server IDs and an empty placeholder', async ({ page }) => {
  await mockApi(page, { config: { body: { blocked_server_id: [456, 789] } } })
  await page.goto('/settings')

  const setting = page.locator('div').filter({ has: page.getByText('Blocked Server ID', { exact: true }) }).filter({ has: page.locator('dd') }).last()
  await expect(setting.locator('dd')).toHaveText('456, 789')

  await mockApi(page, { config: { body: { blocked_server_id: [] } } })
  await page.reload()
  await expect(setting.locator('dd')).toHaveText('-')
})

test('restores results from a JSON backup', async ({ page }) => {
  await mockApi(page, {
    restore: { body: { restored: 1, skipped: 2 } }
  })

  await page.goto('/settings')
  await page.getByRole('button', { name: 'Restore', exact: true }).click()

  const modal = page.getByRole('dialog')
  await expect(modal).toBeVisible()
  await modal.locator('input[type="file"]').setInputFiles({
    name: 'backup.json',
    mimeType: 'application/json',
    buffer: Buffer.from('[{"id": 1}]')
  })

  const request = page.waitForRequest('**/v1/restore/json')
  await modal.getByRole('button', { name: 'Restore', exact: true }).click()

  expect((await request).postDataJSON()).toEqual([{ id: 1 }])
  await expect(page.getByText('Restored 1 results and skipped 2.', { exact: true })).toBeVisible()
})

test('does not show the settings link when an authenticated user is not an admin', async ({ page }) => {
  await mockApi(page, {
    config: {
      body: {
        auth: { enabled: true, admin_group: 'admins' }
      }
    },
    session: { body: { groups: ['readers'] } }
  })

  await page.goto('/')

  await expect(page.getByRole('link', { name: 'Settings' })).toHaveCount(0)
})

test('shows the settings link when an authenticated user is an admin', async ({ page }) => {
  await mockApi(page, {
    config: {
      body: {
        auth: { enabled: true, admin_group: 'admins' }
      }
    },
    session: { body: { groups: ['admins'] } }
  })

  await page.goto('/')

  await expect(page.getByRole('link', { name: 'Settings' })).toBeVisible()
})

test('loads and refreshes current weather and handles errors', async ({ page }) => {
  await mockApi(page, { config: { body: { auth: { enabled: false }, weather: { enabled: true } } } })
  let requests = 0
  await page.route('**/v1/config/weather', async (route) => {
    requests++
    await route.fulfill({
      status: requests === 2 ? 503 : 200,
      json: requests === 2
        ? { message: 'weather is not configured' }
        : { code: { name: 'Slight rain', emoji: '🌧️' }, temperature: 12.5, precipitation: 1.3, wind_speed: 3.2 }
    })
  })

  await page.goto('/settings')
  await page.getByRole('button', { name: 'Get Weather' }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByText('Slight rain')).toBeVisible()
  await expect(dialog.getByText('12.5 °C')).toBeVisible()
  await expect(dialog.getByText('1.3 mm')).toBeVisible()
  await expect(dialog.getByText('3.2 m/s')).toBeVisible()
  await dialog.getByRole('button', { name: 'Refresh weather' }).click()
  await expect(dialog.getByText('Unable to load current weather.')).toBeVisible()
  await dialog.getByRole('button', { name: 'Try again' }).click()
  await expect(dialog.getByText('Slight rain')).toBeVisible()
  expect(requests).toBe(3)
})

for (const scenario of [
  { name: 'no existing job', status: 404, body: {}, enabled: true },
  { name: 'pending job', status: 200, body: { Status: 0 }, enabled: false },
  { name: 'active job', status: 200, body: { Status: 1 }, enabled: false },
  { name: 'completed job', status: 200, body: { Status: 2 }, enabled: true },
  { name: 'failed job', status: 200, body: { Status: 3 }, enabled: true },
  { name: 'status error', status: 500, body: {}, enabled: false }
]) {
  test(`weather backfill availability with ${scenario.name}`, async ({ page }) => {
    await mockApi(page, { config: { body: { auth: { enabled: false }, weather: { historical: { enabled: true } } } } })
    let requests = 0
    await page.route('**/v1/config/weather/backfill', async (route) => {
      requests++
      await route.fulfill({ status: scenario.status, json: scenario.body })
    })
    await page.goto('/settings')
    const button = page.getByRole('button', { name: 'Backfill Weather' })
    if (scenario.enabled) {
      await expect(button).toBeEnabled()
      expect(requests).toBe(1)
    } else {
      await expect(page.getByRole('status')).toBeVisible()
      await expect(button).toBeDisabled()
    }
  })
}

test('disables weather backfill when historical weather is not configured', async ({ page }) => {
  await mockApi(page)
  await page.goto('/settings')
  await expect(page.getByRole('button', { name: 'Backfill Weather' })).toBeDisabled()
  await expect(page.getByText('Historical weather is not configured.')).toBeVisible()
})

test('updates backfill status after starting and allows retry after failure', async ({ page }) => {
  await mockApi(page, { config: { body: { auth: { enabled: false }, weather: { historical: { enabled: true } } } } })
  let starts = 0
  let checks = 0
  await page.route('**/v1/config/weather/backfill', async (route) => {
    if (route.request().method() === 'POST') {
      starts++
      await route.fulfill({ status: starts === 1 ? 500 : 200, json: starts === 1 ? {} : { job_id: 'job-1', created: true } })
    } else {
      checks++
      await route.fulfill({ status: checks === 1 ? 404 : 200, json: checks === 1 ? {} : { Status: checks === 2 ? 1 : 2 } })
    }
  })
  await page.goto('/settings')
  const button = page.getByRole('button', { name: 'Backfill Weather' })
  await expect(button).toBeEnabled()
  await button.click()
  await expect(page.getByText('Unable to start weather backfill. Please try again.')).toBeVisible()
  await expect(button).toBeEnabled()
  await button.click()
  await expect(page.getByText('Weather backfill is already in progress.')).toBeVisible()
  await expect(button).toBeDisabled()
  await expect(page.getByText('Weather backfill completed.')).toBeVisible({ timeout: 10_000 })
  await expect(button).toBeEnabled()
})

test('shows configured weather providers and coordinates', async ({ page }) => {
  await mockApi(page, {
    config: { body: { auth: { enabled: false }, weather: { enabled: true, provider: 'openweathermap', latitude: 0, longitude: -0.12, historical: { enabled: true, provider: 'apifreaks' } } } }
  })
  await page.goto('/settings')
  const card = page.locator('div').filter({ has: page.getByRole('heading', { name: 'Weather', exact: true }) }).filter({ has: page.getByText('Latitude', { exact: true }) }).last()
  const currentProvider = card.getByRole('link', { name: 'OpenWeatherMap' })
  const historicalProvider = card.getByRole('link', { name: 'API Freaks' })
  await expect(currentProvider).toBeVisible()
  await expect(currentProvider).toHaveAttribute('href', 'https://openweathermap.org/api/current?collection=current_forecast')
  await expect(historicalProvider).toBeVisible()
  await expect(historicalProvider).toHaveAttribute('href', 'https://apifreaks.com/api/historical-weather')
  await expect(card.getByText('0', { exact: true })).toBeVisible()
  await expect(card.getByText('-0.12', { exact: true })).toBeVisible()
})

test('shows placeholders for missing weather coordinates and hides disabled weather', async ({ page }) => {
  await mockApi(page, { config: { body: { auth: { enabled: false }, weather: { enabled: true, provider: 'openweathermap', latitude: null, longitude: null } } } })
  await page.goto('/settings')
  const card = page.locator('div').filter({ has: page.getByRole('heading', { name: 'Weather', exact: true }) }).filter({ has: page.getByText('Latitude', { exact: true }) }).last()
  await expect(card.getByText('-', { exact: true })).toHaveCount(2)
  await expect(card.getByText('Historical provider')).toHaveCount(0)
  await mockApi(page, { config: { body: { auth: { enabled: false }, weather: { enabled: false } } } })
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Weather', exact: true })).toHaveCount(0)
})

test('shows paginated audit logs to admins after tokens', async ({ page }) => {
  await mockApi(page, {
    config: { body: { auth: { enabled: true, admin_group: 'admins' } } },
    session: { body: { groups: ['admins'] } }
  })
  await page.route('**/v1/auth/tokens', route => route.fulfill({ json: [] }))
  const requestedPages: string[] = []
  await page.route('**/v1/audit?*', async (route) => {
    const params = new URL(route.request().url()).searchParams
    requestedPages.push(`${params.get('page')}:${params.get('limit')}`)
    const second = params.get('page') === '2'
    await route.fulfill({ json: {
      data: [{ action: second ? 'Delete Token' : 'Create Token', actor: second ? 'Bob' : 'Alice', actor_type: 'user', created_at: '2026-10-25T10:00:00Z' }],
      page: second ? 2 : 1,
      limit: 15,
      total_pages: 2,
      total_rows: 16
    } })
  })

  await page.goto('/settings')
  const headings = page.getByRole('heading')
  await expect(page.getByRole('heading', { name: 'Audit Logs' })).toBeVisible()
  const headingNames = (await headings.allTextContents()).map(name => name.trim())
  expect(headingNames).toEqual(expect.arrayContaining(['Tokens', 'Audit Logs']))
  expect(headingNames.indexOf('Tokens')).toBeLessThan(headingNames.indexOf('Audit Logs'))
  await expect(page.getByText('Alice')).toBeVisible()
  await page.getByRole('button', { name: 'Page 2', exact: true }).click()
  await expect(page.getByText('Bob')).toBeVisible()
  expect(requestedPages).toEqual(['1:15', '2:15'])
})

test('loads audit logs when authentication is disabled', async ({ page }) => {
  await mockApi(page)
  let auditRequests = 0
  await page.route('**/v1/audit**', async (route) => {
    auditRequests++
    await route.fulfill({ json: { data: [], page: 1, limit: 15, total_pages: 1, total_rows: 0 } })
  })
  await page.goto('/settings')
  await expect(page.getByRole('heading', { name: 'Audit Logs' })).toBeVisible()
  await expect.poll(() => auditRequests).toBe(1)
})

test('does not load audit logs for authenticated non-admins', async ({ page }) => {
  await mockApi(page, {
    config: { body: { auth: { enabled: true, admin_group: 'admins' } } },
    session: { body: { groups: ['readers'] } }
  })
  let auditRequests = 0
  await page.route('**/v1/audit**', async (route) => {
    auditRequests++
    await route.fulfill({ json: {} })
  })
  await page.goto('/settings')
  await expect(page).toHaveURL('/')
  await expect(page.getByRole('heading', { name: 'Audit Logs' })).toHaveCount(0)
  expect(auditRequests).toBe(0)
})

test('filters audit logs by multiple actions and resets pagination', async ({ page }) => {
  await mockApi(page, {
    config: { body: { auth: { enabled: true, admin_group: 'admins' } } },
    session: { body: { groups: ['admins'] } }
  })
  await page.route('**/v1/auth/tokens', route => route.fulfill({ json: [] }))
  const requests: { page: string | null, actions: string[] }[] = []
  await page.route('**/v1/audit?*', async (route) => {
    const params = new URL(route.request().url()).searchParams
    requests.push({ page: params.get('page'), actions: params.getAll('actions') })
    await route.fulfill({ json: { data: [], page: Number(params.get('page')), limit: 15, total_pages: 2, total_rows: 16 } })
  })

  await page.goto('/settings')
  await page.getByRole('button', { name: 'Page 2' }).click()
  await expect.poll(() => requests.at(-1)?.page).toBe('2')
  await page.getByRole('button', { name: 'All actions' }).click()
  await page.getByRole('menuitemcheckbox', { name: 'Create Token' }).click()
  await expect.poll(() => requests.at(-1)).toEqual({ page: '1', actions: ['Create Token'] })
  await page.getByRole('menuitemcheckbox', { name: 'Run Test' }).click()
  await expect.poll(() => requests.at(-1)).toEqual({ page: '1', actions: ['Create Token', 'Run Test'] })
  await page.getByRole('menuitemcheckbox', { name: 'Create Token' }).click()
  await page.getByRole('menuitemcheckbox', { name: 'Run Test' }).click()
  await expect.poll(() => requests.at(-1)).toEqual({ page: '1', actions: [] })
})

test('refreshes audit logs after creating a token and links to test results', async ({ page }) => {
  await mockApi(page, {
    config: { body: { auth: { enabled: true, admin_group: 'admins' } } },
    session: { body: { groups: ['admins'] } }
  })
  await page.route('**/v1/auth/tokens', async (route) => {
    await route.fulfill({ json: route.request().method() === 'POST' ? { secret: 'test-secret' } : [] })
  })
  let auditRequests = 0
  const slotWarnings: string[] = []
  page.on('console', (message) => {
    if (message.text().includes('Non-function value encountered for default slot')) slotWarnings.push(message.text())
  })
  await page.route('**/v1/audit?*', async (route) => {
    auditRequests++
    await route.fulfill({ json: {
      data: [{ action: 'Run Test', target: { id: 'result-1' }, actor_type: 'user' }],
      page: 1,
      limit: 15,
      total_pages: 1,
      total_rows: 1
    } })
  })

  await page.goto('/settings')
  await expect(page.getByRole('link', { name: 'result-1' })).toHaveAttribute('href', '/results/result-1')
  await page.getByRole('button', { name: 'New', exact: true }).click()
  await page.getByLabel('Token name').fill('Test token')
  await page.getByRole('button', { name: 'Create token', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Auth Token' })).toBeVisible()
  await expect.poll(() => auditRequests).toBe(2)
  expect(slotWarnings).toEqual([])
})

test('keeps audit rows visible while refreshing', async ({ page }) => {
  await mockApi(page, {
    config: { body: { auth: { enabled: true, admin_group: 'admins' } } },
    session: { body: { groups: ['admins'] } }
  })
  await page.route('**/v1/auth/tokens', route => route.fulfill({ json: [] }))
  let releaseRefresh: () => void = () => {}
  const refreshPending = new Promise<void>((resolve) => {
    releaseRefresh = resolve
  })
  let requests = 0
  await page.route('**/v1/audit?*', async (route) => {
    requests++
    if (requests === 2) await refreshPending
    await route.fulfill({ json: {
      data: [{ action: 'Create Token', actor: requests === 1 ? 'Original actor' : 'Updated actor' }],
      page: 1,
      limit: 15,
      total_pages: 1,
      total_rows: 1
    } })
  })

  await page.goto('/settings')
  await expect(page.getByText('Original actor')).toBeVisible()
  await page.getByRole('button', { name: 'All actions' }).click()
  await page.getByRole('menuitemcheckbox', { name: 'Create Token' }).click()
  await expect.poll(() => requests).toBe(2)
  await expect(page.getByText('Original actor')).toBeVisible()
  releaseRefresh()
  await expect(page.getByText('Updated actor')).toBeVisible()
})
