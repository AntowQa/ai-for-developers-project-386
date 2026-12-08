import assert from "node:assert/strict";
import { chromium } from "playwright";

const baseURL = process.argv[2];
if (!baseURL) throw new Error("Укажите URL сервиса для создания тестовой встречи");
const browser = await chromium.launch();
try {
  const page = await browser.newPage({ baseURL });
  const eventTypeId = crypto.randomUUID();
  const title = "Консультация " + eventTypeId.slice(0, 8);
  const email = "guest@example.org";
  await page.goto("/owner", { timeout: 120_000 });
  await page.getByLabel("ID встречи").fill(eventTypeId);
  await page.getByLabel("Название").fill(title);
  await page.getByLabel("Длительность, мин").fill("60");
  await page.getByRole("button", { name: "Создать встречу" }).click();
  await page.getByRole("heading", { name: title }).waitFor();

  await page.goto("/booking");
  const slotsResponse = page.waitForResponse((r) => r.url().endsWith("/" + eventTypeId + "/slots"));
  await page.getByRole("button", { name: title, exact: true }).click();
  const { slots } = await (await slotsResponse).json();
  const halfHour = 30 * 60 * 1000;
  const earliestStart = Date.now() + 5 * 60 * 1000;
  const slot = slots.find(
    (s, i) =>
      Date.parse(s.startsAt) > earliestStart &&
      Date.parse(slots[i + 1]?.startsAt) - Date.parse(s.startsAt) === halfHour,
  );
  assert.ok(slot, "Нужны два свободных старта с разницей в полчаса");
  const start = new Date(slot.startsAt);
  const format = (options) =>
    new Intl.DateTimeFormat("ru-RU", { timeZone: "Europe/Moscow", ...options }).format(start);
  await page
    .getByRole("button", {
      name: new RegExp("^" + format({ day: "numeric", month: "long" }) + ","),
    })
    .click();
  await page
    .getByRole("button", { name: format({ hour: "2-digit", minute: "2-digit" }), exact: true })
    .click();
  await page.getByLabel("Имя", { exact: true }).fill("Тестовый гость");
  await page.getByLabel("Email", { exact: true }).fill(email);
  const response = page.waitForResponse(
    (r) => r.url().endsWith("/api/bookings") && r.request().method() === "POST",
  );
  await page.getByRole("button", { name: "Подтвердить" }).click();
  const created = await response;
  assert.equal(created.status(), 201);
  const booking = await created.json();
  await page.getByRole("heading", { name: "Запись подтверждена" }).waitFor();

  const conflict = await page.request.post("/api/bookings", {
    data: {
      eventTypeId,
      startsAt: new Date(start.getTime() + halfHour).toISOString(),
      guestName: "Второй гость",
      guestEmail: "second@example.org",
    },
  });
  assert.equal(conflict.status(), 409);
  assert.equal((await conflict.json()).code, "slot_conflict");
  await page.goto("/owner/bookings");
  const row = page
    .getByRole("listitem")
    .filter({ has: page.getByRole("heading", { name: title }) });
  await row.getByText(email, { exact: true }).waitFor();
  assert.equal(await row.count(), 1);
  console.log(
    `Создана запись ${booking.id} на ${booking.startsAt}. В списке владельца одна запись, пересечение отклонено (409 slot_conflict).`,
  );
} finally {
  await browser.close();
}
