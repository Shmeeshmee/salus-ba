import { expect, test, type Page } from '@playwright/test'
import { required, signIn } from './signin'

// The web side of TestVisitClose_TheDoctorClosesAVisitThePatientLeftSignsItsReportAfterAndOnlyTheAdminSeesTheReason
// (test/e2e/visit_close_test.go, plan visit-close), which makes the synthetic clinic, an in-person visit the patient
// arrived for, and runs each test as its role. At 390 px, nothing wider than the screen. The texts are the catalogs'
// (web/src/i18n/visitReport/en.json). E2E_WALK_DIR, when set, keeps a screenshot of each step there.
test.use({ locale: 'en', viewport: { width: 390, height: 844 } })

const anamnesis = 'Placeholder history typed in the e2e journey'

test('closes the visit because the patient left, and its report stays open, as the practitioner', async ({ page }) => {
  await signIn(page)
  await page.goto(`/appointments/${required('E2E_APPOINTMENT_ID')}`)
  const report = page.getByRole('region', { name: 'Visit report' })
  await expect(report.getByRole('button', { name: 'Did not come' })).toBeVisible()
  await report.getByRole('button', { name: 'Start visit' }).click()

  const box = report.getByRole('textbox', { name: /^Anamnesis/ })
  await expect(report.getByRole('button', { name: 'Finish visit' })).toBeDisabled()
  await expect(report.getByText('The visit can be finished once its report is signed.')).toBeVisible()
  await box.fill(anamnesis)
  await expect(report.getByRole('status').filter({ hasText: /^Saved$/ })).toBeVisible()
  await shot(page, '01-finish-off-until-signed')

  await report.getByRole('button', { name: 'Close without a report' }).click()
  const dialog = report.getByRole('dialog', { name: 'Close the visit without a report' })
  await expect(dialog.getByRole('radio', { name: 'The patient left' })).toBeChecked()
  await shot(page, '02-close-dialog')
  await dialog.getByRole('button', { name: 'Close visit' }).click()
  await expect(report.getByText('Closed without a report: the patient left.')).toBeVisible()
  await expect(page.getByText('Fulfilled', { exact: true })).toBeVisible()
  await expect(report.getByRole('button', { name: 'Finish visit' })).toHaveCount(0)
  await shot(page, '03-closed-with-reason')

  await page.reload()
  await expect(report.getByText('Closed without a report: the patient left.')).toBeVisible()
  await expect(box).toHaveValue(anamnesis)
  await expect(report.getByRole('button', { name: 'Sign report' })).toBeVisible()
  await shot(page, '04-report-open-after-close')
})

test('sees how the visit ended and its reason, and nothing of the report, as the admin', async ({ page }) => {
  await signIn(page)
  await page.goto(`/appointments/${required('E2E_APPOINTMENT_ID')}`)
  const visit = page.getByRole('region', { name: 'Visit', exact: true })
  await expect(visit.getByText('The visit was closed without a signed report.')).toBeVisible()
  await expect(visit.getByText('Closed without a report: the patient left.')).toBeVisible()
  await expect(visit.getByText('The report was signed after the visit was closed.')).toBeVisible()
  await expect(page.getByRole('region', { name: 'Visit report' })).toHaveCount(0)
  await expect(page.getByText(anamnesis)).toHaveCount(0)
  await shot(page, '05-admin-sees-the-reason')
})

// shot checks that nothing is wider than the screen, and keeps a screenshot when E2E_WALK_DIR is set.
async function shot(page: Page, name: string) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390)
  const dir = process.env.E2E_WALK_DIR
  if (dir) await page.screenshot({ path: `${dir}/390-visit-close-${name}.png`, animations: 'disabled' })
}
