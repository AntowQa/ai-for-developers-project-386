import assert from "node:assert/strict";
import { test } from "node:test";
import { chromium } from "playwright";

test("владелец создаёт встречу, которую гость видит в каталоге", async (t) => {
  const browser = await chromium.launch();
  t.after(() => browser.close());
  const page = await browser.newPage({
    baseURL: process.env.BOOKING_BASE_URL,
    viewport: { width: 320, height: 640 },
    isMobile: true,
    hasTouch: true,
  });
  page.setDefaultTimeout(5000);
  await page.goto("/");
  await page.getByRole("link", { name: "Панель владельца" }).click();
  const title = page.getByLabel("Название");
  const id = page.getByLabel("ID встречи");
  await id.fill("с пробелами");
  assert.equal(await id.evaluate((field) => field.checkValidity()), false);
  await id.fill("Portfolio_25-min");
  const duration = page.getByLabel("Длительность, мин");
  await title.fill("Разбор портфолио");
  for (const [value, valid] of [
    ["0", false],
    ["541", false],
    ["1.5", false],
    ["1", true],
    ["540", true],
    ["25", true],
  ]) {
    await duration.fill(value);
    assert.equal(await duration.evaluate((field) => field.checkValidity()), valid);
  }
  await page.getByLabel("Описание").fill("Обсудим три проекта");
  await page.getByRole("button", { name: "Создать встречу" }).click();
  await page.getByRole("heading", { name: "Разбор портфолио" }).waitFor();
  await page.getByText("ID: Portfolio_25-min", { exact: true }).waitFor();
  await id.fill("Portfolio_25-min");
  await title.fill("Другой звонок");
  await duration.fill("30");
  await page.getByRole("button", { name: "Создать встречу" }).click();
  await page.getByText("Этот ID встречи уже занят", { exact: true }).waitFor();
  const generate = page.getByRole("button", { name: "Сгенерировать UUID" });
  await generate.click();
  const uuidV4 = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
  const firstId = await id.inputValue();
  assert.match(firstId, uuidV4);
  await generate.click();
  const generatedId = await id.inputValue();
  assert.match(generatedId, uuidV4);
  assert.notEqual(generatedId, firstId);
  assert.equal(await title.inputValue(), "Другой звонок");
  await page.getByRole("button", { name: "Создать встречу" }).click();
  await page.getByText(`ID: ${generatedId}`, { exact: true }).waitFor();
  assert.equal(await id.inputValue(), "");
  await page.goto("/booking");
  const event = page.getByRole("listitem").filter({ hasText: "Разбор портфолио" });
  await event.getByText("25 мин", { exact: true }).waitFor();
  await event.getByText("Обсудим три проекта", { exact: true }).waitFor();
  const slots = page.waitForResponse((response) =>
    response.url().endsWith("/api/event-types/Portfolio_25-min/slots"),
  );
  await event.getByRole("button", { name: "Разбор портфолио" }).click();
  assert.equal((await slots).status(), 200);
});
