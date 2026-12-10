/// <reference lib="dom" />
import { expect, test } from '@playwright/test'

test.beforeEach(async ({ page }) => {
  const response = await page.request.get('/api/users')
  const { items } = await response.json()
  const session = await page.request.post('/api/session', { data: { user_id: items[0].id } })
  expect(session.ok()).toBeTruthy()
})

test('tokens, navigation, focus and responsive menu', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto('/')
  await expect(page).toHaveURL(/\/rayado$/)
  const styles = await page.locator('body').evaluate(body => {
    const computed = getComputedStyle(body)
    const probe = document.createElement('div')
    probe.style.backgroundColor = 'var(--color-bg)'
    probe.style.fontFamily = 'var(--font-family)'
    body.append(probe)
    const token = getComputedStyle(probe)
    const result = [computed.backgroundColor, token.backgroundColor, computed.fontFamily, token.fontFamily]
    probe.remove()
    return result
  })
  expect(styles[0]).toBe(styles[1])
  expect(styles[2]).toBe(styles[3])
  const nav = page.getByRole('navigation', { name: 'Menú principal' })
  await expect(nav).toBeVisible()
  const current = await (await page.request.get('/api/session')).json()
  await expect(page.locator('header')).toContainText(`${current.name} ${current.lastname}`)
  for (const label of ['Rayado', 'Cuentas', 'TDC', 'Bancos', 'Servicios', 'Tipos de movimiento', 'Conciliación']) {
    const link = nav.getByRole('link', { name: label, exact: true })
    await link.click()
    await expect(page.getByRole('heading', { name: label, exact: true })).toBeVisible()
    await expect(link).toHaveAttribute('aria-current', 'page')
    await link.focus()
    await page.keyboard.press('Tab')
    await page.keyboard.press('Shift+Tab')
    await expect(link).toBeFocused()
    const outline = await link.evaluate(el => getComputedStyle(el).outlineStyle)
    expect(outline).not.toBe('none')
  }
  await page.setViewportSize({ width: 375, height: 800 })
  const button = page.getByRole('button', { name: 'Abrir menú' })
  await expect(nav).toBeHidden()
  await button.focus()
  await page.keyboard.press('Tab')
  await page.keyboard.press('Shift+Tab')
  await expect(button).toBeFocused()
  expect(await button.evaluate(el => getComputedStyle(el).outlineStyle)).not.toBe('none')
  await button.click()
  await expect(button).toHaveAttribute('aria-expanded', 'true')
  await expect(nav).toBeVisible()
  await nav.getByRole('link', { name: 'Cuentas', exact: true }).click()
  await expect(nav).toBeHidden()
  await expect(button).toHaveAttribute('aria-expanded', 'false')
})

test('proxy passes the path through to the backend', async ({ page }) => {
  await page.goto('/')
  const result = await page.evaluate(async () => {
    const response = await fetch('/api/qa-proxy-check')
    return { status: response.status, body: await response.text() }
  })
  expect(result).toEqual({ status: 404, body: '404 page not found\n' })
})
