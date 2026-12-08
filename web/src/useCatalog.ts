import { useEffect, useState } from "react";
import type { components } from "@/gen/schema";
import { getEventTypes } from "@/gen/sdk";

export function useCatalog() {
  const [catalog, setCatalog] = useState<components["schemas"]["Catalog"]>();
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      try {
        const { data } = await getEventTypes({ signal: controller.signal });
        if (controller.signal.aborted) return;
        if (data) setCatalog(data);
        else setFailed(true);
      } catch {
        if (!controller.signal.aborted) setFailed(true);
      }
    }
    void load();
    return () => controller.abort();
  }, []);

  return { catalog, failed, setCatalog };
}
