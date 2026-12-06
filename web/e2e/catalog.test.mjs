import { test } from "node:test";
import { chromium } from "playwright";

test("гость открывает каталог из базы данных с главной страницы", async (t) => {
  const browser = await chromium.launch();
  t.after(() => browser.close());
  const page = await browser.newPage({ baseURL: process.env.BOOKING_BASE_URL });
  page.setDefaultTimeout(5000);
  await page.goto("/");
  await page.getByRole("link", { name: "Записаться на звонок" }).click();
  await page.getByRole("heading", { name: "Консультация" }).waitFor();
  await page.getByText("30 мин", { exact: true }).waitFor();
  await page.getByText("Анна", { exact: true }).waitFor();
  await page.getByText("Europe/Moscow", { exact: true }).waitFor();
});
