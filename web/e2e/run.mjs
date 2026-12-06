import { spawn } from "node:child_process";
import { readdir } from "node:fs/promises";
import { preview } from "vite";

const server = await preview({
  preview: {
    host: "127.0.0.1",
    port: 0,
    proxy: { "/api": process.env.BOOKING_API_URL },
  },
});

try {
  const tests = (await readdir("e2e"))
    .filter((name) => name.endsWith(".test.mjs"))
    .map((name) => `e2e/${name}`);
  if (!tests.length) throw new Error("No browser tests found");
  const child = spawn(process.execPath, ["--test", "--test-concurrency=1", ...tests], {
    env: { ...process.env, BOOKING_BASE_URL: server.resolvedUrls.local[0] },
    stdio: "inherit",
  });
  process.exitCode = await new Promise((resolve, reject) => {
    child.once("error", reject);
    child.once("exit", (code) => resolve(code ?? 1));
  });
} finally {
  await server.close();
}
