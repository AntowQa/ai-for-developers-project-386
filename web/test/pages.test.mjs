import assert from "node:assert/strict";
import { after, before, test } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { createServer } from "vite";

let server;
let App;

before(async () => {
  server = await createServer({ server: { middlewareMode: true, ws: false }, appType: "custom" });
  ({ default: App } = await server.ssrLoadModule("/src/App.tsx"));
});

after(async () => {
  await server?.close();
});

test("главная объясняет назначение сервиса и ведёт на страницу записи", () => {
  const html = renderToStaticMarkup(createElement(App, { pathname: "/" }));

  assert.match(html, /<h1[^>]*>Запись на звонок<\/h1>/);
  assert.match(html, /Выберите встречу и время в календаре/);
  assert.match(html, /<a\b[^>]*href="\/booking"[^>]*>Записаться на звонок<\/a>/);
});

test("страница записи показывает состояние загрузки и ссылку на главную", () => {
  const html = renderToStaticMarkup(createElement(App, { pathname: "/booking" }));

  assert.match(html, /<h1[^>]*>Запись на звонок<\/h1>/);
  assert.match(html, /Загружаем каталог/);
  assert.match(html, /<a\b[^>]*href="\/"[^>]*>На главную<\/a>/);
});
