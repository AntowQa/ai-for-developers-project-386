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
  const starts = page.getByRole("group", { name: "Время начала по Москве" });
  const desktopDates = await dates.boundingBox();
  const desktopStarts = await starts.boundingBox();
  assert.ok(desktopStarts.x >= desktopDates.x + desktopDates.width);
  await page.setViewportSize({ width: 390, height: 844 });
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth));
  const mobileDates = await dates.boundingBox();
  const mobileStarts = await starts.boundingBox();
  assert.ok(mobileStarts.y >= mobileDates.y + mobileDates.height);
  await page.getByRole("button", { name: "09:00", exact: true }).click();
  await page.getByText("09:00–09:30", { exact: true }).waitFor();
});

test("открытый календарь убирает начавшийся слот и сдвигается в московскую полночь", async (t) => {
  async function setServerTime(at) {
    const clock = new URL(process.env.BOOKING_CLOCK_URL);
    clock.searchParams.set("at", at);
    assert.equal((await fetch(clock, { method: "PUT" })).status, 204);
  }
  t.after(() => setServerTime("2026-12-07T07:10:00Z"));
  await setServerTime("2026-12-07T07:29:59Z");
  const browser = await chromium.launch();
  t.after(() => browser.close());
  const page = await browser.newPage({ baseURL: process.env.BOOKING_BASE_URL });
  page.setDefaultTimeout(5000);
  // A device clock in a different year must still expire slots at the server's boundary.
  await page.clock.install({ time: new Date("2028-01-01T00:00:00Z") });
  await page.clock.pauseAt(new Date("2028-01-01T00:01:00Z"));
  await page.goto("/booking");
  await page.getByRole("button", { name: "Консультация", exact: true }).click();
  const today = page.getByRole("button", { name: /^7 декабря/ });
  await today.click();
  const firstSlot = page.getByRole("button", { name: "10:30", exact: true });
  await page.clock.fastForward(999);
  await firstSlot.waitFor();
  await setServerTime("2026-12-07T07:30:00Z");
  await page.clock.fastForward(1);
  await firstSlot.waitFor({ state: "detached" });
  await page.getByRole("button", { name: "11:00", exact: true }).click();
  await page.getByLabel("Имя", { exact: true }).fill("Антон");

  // Resume a background tab just before midnight; its previous timer is now obsolete.
  await setServerTime("2026-12-07T20:59:59Z");
  await page.evaluate(() => window.dispatchEvent(new Event("focus")));
  await page.getByText("Это время больше недоступно. Выберите другой слот.").waitFor();
  assert.equal(await page.getByLabel("Имя", { exact: true }).inputValue(), "Антон");
  assert.equal(await page.getByRole("button", { name: "Подтвердить" }).isDisabled(), true);
  await page.getByRole("button", { name: "Назад к выбору времени" }).click();
  assert.equal(await today.isDisabled(), true);
  await page.clock.fastForward(999);
  await today.waitFor();
  await setServerTime("2026-12-07T21:00:00Z");
  await page.clock.fastForward(1);
  await page.getByRole("button", { name: /^21 декабря/ }).waitFor();
  assert.equal(await today.count(), 0);
  assert.equal(
    await page.getByRole("group", { name: "Дата встречи" }).getByRole("button").count(),
    14,
  );
});
