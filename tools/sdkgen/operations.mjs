import { readFile, writeFile } from "node:fs/promises";
import { parse } from "yaml";

const [input, output] = process.argv.slice(2);
const { paths } = parse(await readFile(input, "utf8"));
const lines = [
  "// Generated from the OpenAPI contract. Run mise run generate to update.",
  'import { wrapAsPathBasedClient } from "openapi-fetch";',
  'import { api } from "@/lib/api";',
  "",
  "const client = wrapAsPathBasedClient(api);",
  "",
];
for (const [path, methods] of Object.entries(paths)) {
  for (const [method, operation] of Object.entries(methods)) {
    if (operation.operationId) {
      lines.push(`export const ${operation.operationId} = client[${JSON.stringify(path)}].${method.toUpperCase()};`);
    }
  }
}
await writeFile(output, lines.join("\n") + "\n");
