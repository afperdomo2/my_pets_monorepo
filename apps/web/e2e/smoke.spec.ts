import { test, expect } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'

test('login accesible y sin violaciones críticas', async ({ page }) => {
  await page.goto('/login')
  await expect(page.getByRole('heading', { level: 1 })).toContainText('Bienvenido')
  const results = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa']).analyze()
  expect(results.violations.filter((v) => v.impact === 'critical' || v.impact === 'serious')).toEqual([])
})
