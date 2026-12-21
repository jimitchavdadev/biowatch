import { test, expect } from '@playwright/test';

const EXECUTABLE_PATH =
  process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH ||
  '/home/zoro/.cache/ms-playwright/chromium_headless_shell-1243/chrome-headless-shell-linux64/chrome-headless-shell';

test.use({
  launchOptions: { executablePath: EXECUTABLE_PATH },
});

test.describe('BioWatch E2E Suite', () => {
  test('full device, telemetry, alert, work-order, service persistence, and responsive layouts', async ({ page }) => {
    const consoleErrors: string[] = [];
    const pageErrors: string[] = [];
    page.on('console', (m) => {
      if (m.type() === 'error') consoleErrors.push(m.text());
    });
    page.on('pageerror', (e) => pageErrors.push(e.message));

    await page.goto('http://localhost:4106');
    await expect(page.getByRole('heading', { name: 'BioWatch Medical Equipment Reliability' })).toBeVisible();
    await expect(page.getByText('Siemens Magnetom Vida 3T', { exact: true })).toBeVisible();

    // 1. Register a new device
    const uniqueSerial = `E2E-${Date.now()}`;
    await page.getByRole('button', { name: '+ Register Device' }).click();
    await page.getByLabel('Serial Number').fill(uniqueSerial);
    await page.getByLabel('Device Name').fill('E2E Cardiac Monitor');
    await page.getByRole('button', { name: 'Save Device' }).click();
    await expect(page.getByText('Device registered')).toBeVisible();
    await expect(page.getByText('E2E Cardiac Monitor').first()).toBeVisible();

    // 2. Duplicate serial triggers clean error banner
    await page.getByRole('button', { name: '+ Register Device' }).click();
    await page.getByLabel('Serial Number').fill(uniqueSerial);
    await page.getByLabel('Device Name').fill('Duplicate Monitor');
    await page.getByRole('button', { name: 'Save Device' }).click();
    await expect(page.getByRole('alert')).toContainText('already exists');
    await page.getByRole('button', { name: 'Cancel' }).click();

    // 3. Search device and select it for critical telemetry
    await page.getByLabel('Target Equipment').selectOption({ label: `E2E Cardiac Monitor (${uniqueSerial})` });
    await page.getByLabel('Temperature (°C)').fill('60');
    await page.getByRole('button', { name: 'Ingest Telemetry' }).click();
    await expect(page.getByText('Alert triggered (CRITICAL)')).toBeVisible();
    await expect(page.getByText('Recent Telemetry Stream')).toBeVisible();

    // 4. Acknowledge alert and transition auto-escalated work order
    const ackBtn = page.getByRole('button', { name: 'Acknowledge' }).first();
    await ackBtn.click();
    await expect(page.getByText('Alert acknowledged')).toBeVisible();

    const startBtn = page.getByRole('button', { name: 'Start' }).first();
    await startBtn.click();
    await expect(page.getByText('Work order marked IN_PROGRESS')).toBeVisible();

    const completeBtn = page.getByRole('button', { name: 'Complete' }).first();
    await completeBtn.click();
    await expect(page.getByText('Work order marked COMPLETED')).toBeVisible();

    // 5. Create a manual work order and filter devices
    await page.getByRole('button', { name: '+ New Work Order' }).click();
    await page.getByLabel('Title').fill('Inspect cooling manifold');
    await page.getByRole('button', { name: 'Create Work Order' }).click();
    await expect(page.getByText('Work order created')).toBeVisible();

    await page.getByLabel('Filter devices').fill('Cardiac');
    await expect(page.getByText('Device Registry (1)')).toBeVisible();
    await page.getByLabel('Filter devices').fill('');

    // 6. Log maintenance service and verify persistence across reload
    await page.getByLabel('Technician').fill('R. Nair, BMET');
    await page.getByLabel('Downtime (mins)').fill('35');
    await page.getByRole('button', { name: 'Log Maintenance Service' }).click();
    await expect(page.getByText('Service record saved')).toBeVisible();

    await page.reload();
    await expect(page.getByText('E2E Cardiac Monitor').first()).toBeVisible();
    await expect(page.getByText('Inspect cooling manifold').first()).toBeVisible();
    await expect(page.getByText('R. Nair, BMET').first()).toBeVisible();

    // 7. Responsive viewports check (no horizontal overflow)
    for (const vp of [
      { name: 'desktop', width: 1440, height: 900 },
      { name: 'tablet', width: 768, height: 1024 },
      { name: 'mobile', width: 390, height: 844 },
    ]) {
      await page.setViewportSize({ width: vp.width, height: vp.height });
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth);
      expect(overflow).toBe(false);
      await page.screenshot({ path: `../test-results/remediated-${vp.name}.png`, fullPage: true });
    }

    const unexpectedConsoleErrors = consoleErrors.filter((msg) => !msg.includes('409 (Conflict)'));
    expect(unexpectedConsoleErrors).toEqual([]);
    expect(pageErrors).toEqual([]);
  });
});
