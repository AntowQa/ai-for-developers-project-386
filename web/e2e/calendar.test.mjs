import assert from "node:assert/strict";
import { test } from "node:test";
import { chromium } from "playwright";

test("гость выбирает доступный день и интервал по Москве", async (t) => {
  const browser = await chromium.launch();
  t.after(() => browser.close());
  const page = await browser.newPage({
    baseURL: process.env.BOOKING_BASE_URL,
    timezoneId: "America/Los_Angeles",
  });
  page.setDefaultTimeout(5000);
  await page.goto("/booking");
  await page.getByRole("button", { name: "Консультация", exact: true }).click();
  const dates = page.getByRole("group", { name: "Дата встречи" });
  await dates.getByRole("button", { name: /^7 декабря/ }).waitFor();
  assert.equal(await dates.getByRole("button").count(), 14);
  assert.equal(await dates.getByRole("button", { name: /^12 декабря/ }).isDisabled(), true);
  assert.equal(await dates.getByRole("button", { name: /^20 декабря/ }).isDisabled(), true);
  await dates.getByRole("button", { name: /^8 декабря/ }).click();
  await page.getByRole("button", { name: "09:00", exact: true }).click();
  await page.getByText("09:00–09:30", { exact: true }).waitFor();
});
