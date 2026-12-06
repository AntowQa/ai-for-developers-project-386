import { useEffect, useState } from "react";
import type { components } from "@/gen/schema";
import { getEventTypes } from "@/gen/sdk";

import { SlotCalendar } from "./SlotCalendar";

export function BookingPage() {
  const [catalog, setCatalog] = useState<components["schemas"]["Catalog"]>();
  const [selectedEvent, setSelectedEvent] = useState<components["schemas"]["EventType"]>();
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

  return (
    <main className="mx-auto max-w-2xl space-y-8 px-6 py-10 sm:py-16">
      <header className="space-y-4">
        <a className="text-sm underline underline-offset-4" href="/">
          На главную
        </a>
        <h1 className="text-3xl font-semibold tracking-tight">Запись на звонок</h1>
      </header>
      {failed && <p role="alert">Не удалось загрузить каталог. Обновите страницу.</p>}
      {!catalog && !failed && <p role="status">Загружаем каталог…</p>}
      {catalog && (
        <>
          <dl className="flex flex-wrap gap-x-12 gap-y-3 border-b pb-6">
            <div>
              <dt className="text-sm text-muted-foreground">Владелец календаря</dt>
              <dd className="font-medium">{catalog.owner.displayName}</dd>
            </div>
            <div>
              <dt className="text-sm text-muted-foreground">Часовой пояс</dt>
              <dd>{catalog.owner.timeZone}</dd>
            </div>
          </dl>
          {selectedEvent ? (
            <SlotCalendar
              key={selectedEvent.id}
              event={selectedEvent}
              owner={catalog.owner}
              onBack={() => setSelectedEvent(undefined)}
            />
          ) : (
            <section aria-labelledby="event-types" className="space-y-4">
              <h2 id="event-types" className="text-xl font-semibold">
                Типы встреч
              </h2>
              {catalog.eventTypes.length === 0 && <p>Пока нет типов встреч для записи.</p>}
              <ul className="grid gap-3">
                {catalog.eventTypes.map((event) => (
                  <li key={event.id} className="space-y-2 rounded-lg border p-5">
                    <div className="flex flex-wrap items-baseline justify-between gap-2">
                      <h3 className="text-lg font-medium">
                        <button
                          type="button"
                          className="underline underline-offset-4 hover:text-primary"
                          onClick={() => setSelectedEvent(event)}
                        >
                          {event.title}
                        </button>
                      </h3>
                      <span className="text-sm text-muted-foreground">
                        {event.durationMinutes} мин
                      </span>
                    </div>
                    {event.description && <p>{event.description}</p>}
                  </li>
                ))}
              </ul>
            </section>
          )}
        </>
      )}
    </main>
  );
}
