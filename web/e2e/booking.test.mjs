import assert from "node:assert/strict";
import { test } from "node:test";
import { chromium } from "playwright";

test("после конфликта гость сохраняет данные и подтверждает другое время", async (t) => {
  const browser = await chromium.launch();
  t.after(() => browser.close());
  const page = await browser.newPage({
    baseURL: process.env.BOOKING_BASE_URL,
    viewport: { width: 320, height: 640 },
    isMobile: true,
    hasTouch: true,
  });
  page.setDefaultTimeout(5000);
  await page.goto("/booking");
  await page.getByRole("button", { name: "Консультация", exact: true }).click();
  await page.getByRole("button", { name: /^9 декабря/ }).click();
  await page.getByRole("button", { name: "14:00", exact: true }).click();
  await page.getByLabel("Имя", { exact: true }).fill("Ирина");
  await page.getByLabel("Email", { exact: true }).fill("irina@example.org");
  await page.getByLabel("Комментарий").fill("Обсудим макет");

  const catalog = await (await page.request.get("/api/event-types")).json();
  const event = catalog.eventTypes.find((entry) => entry.title === "Консультация");
  const otherGuest = await page.request.post("/api/bookings", {
    data: {
      eventTypeId: event.id,
      startsAt: "2026-12-09T14:00:00+03:00",
      guestName: "Сергей",
      guestEmail: "sergey@example.org",
    },
  });
  assert.equal(otherGuest.status(), 201);
  await page.getByRole("button", { name: "Подтвердить" }).click();
  await page.getByText("Это время уже занято. Выберите другой слот").waitFor();
  await page.getByRole("button", { name: "14:30", exact: true }).waitFor();
  assert.equal(await page.getByRole("button", { name: "14:00", exact: true }).count(), 0);
  await page.getByRole("button", { name: "14:30", exact: true }).click();
  assert.equal(await page.getByLabel("Имя", { exact: true }).inputValue(), "Ирина");
  assert.equal(await page.getByLabel("Email", { exact: true }).inputValue(), "irina@example.org");
  assert.equal(await page.getByLabel("Комментарий").inputValue(), "Обсудим макет");
  await page.getByRole("button", { name: "Подтвердить" }).click();
  await page.getByRole("heading", { name: "Запись подтверждена" }).waitFor();
  await page.getByText("14:30–15:00", { exact: true }).waitFor();
});
