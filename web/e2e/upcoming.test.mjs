import { test } from "node:test";
import { chromium } from "playwright";

test("подтверждённая гостем встреча видна владельцу до окончания", async (t) => {
  const browser = await chromium.launch();
  t.after(() => browser.close());
  const page = await browser.newPage({
    baseURL: process.env.BOOKING_BASE_URL,
    timezoneId: "America/Los_Angeles",
  });
  page.setDefaultTimeout(5000);

  await page.goto("/booking");
  await page.getByRole("button", { name: "Консультация", exact: true }).click();
  await page.getByRole("button", { name: /^10 декабря/ }).click();
  await page.getByRole("button", { name: "11:30", exact: true }).click();
  await page.getByLabel("Имя", { exact: true }).fill("Вера");
  await page.getByLabel("Email", { exact: true }).fill("vera@example.org");
  await page.getByLabel("Комментарий").fill("Вопрос о расписании");
  await page.getByRole("button", { name: "Подтвердить" }).click();
  await page.getByRole("heading", { name: "Запись подтверждена" }).waitFor();
  await page.getByText("Консультация", { exact: true }).waitFor();
  const meetingTime = /10 декабря 2026.*11:30–12:00.*Europe\/Moscow/;
  await page.getByText(meetingTime).waitFor();

  const listOpened = new Date("2026-12-07T07:10:00Z");
  await page.clock.install({ time: new Date("2026-12-07T07:09:00Z") });
  await page.clock.pauseAt(listOpened);
  await page.goto("/owner");
  await page.getByRole("link", { name: "Предстоящие встречи" }).click();
  const booking = page.getByRole("listitem").filter({ hasText: "vera@example.org" });
  await booking.getByRole("heading", { name: "Консультация", exact: true }).waitFor();
  await booking.getByText(meetingTime).waitFor();
  await booking.getByText("Вера", { exact: true }).waitFor();
  await booking.getByText("vera@example.org", { exact: true }).waitFor();
  await booking.getByText("Вопрос о расписании", { exact: true }).waitFor();

  const endsAt = new Date("2026-12-10T09:00:00Z");
  await page.clock.fastForward(endsAt.getTime() - listOpened.getTime() - 1);
  await booking.waitFor({ state: "visible" });
  await page.clock.fastForward(1);
  await booking.waitFor({ state: "detached" });
  await page.clock.fastForward(14 * 24 * 60 * 60 * 1000);
  await page.getByText("Пока нет предстоящих встреч.", { exact: true }).waitFor();
});
