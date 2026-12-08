import { useState } from "react";
import { ChevronRight, Clock3 } from "lucide-react";
import type { components } from "@/gen/schema";
import { useCatalog } from "./useCatalog";
import { SlotCalendar } from "./SlotCalendar";
import { BookingSteps } from "./BookingSteps";

export function BookingPage() {
  const { catalog, failed } = useCatalog();
  const [selectedEvent, setSelectedEvent] = useState<components["schemas"]["EventType"]>();

  return (
    <main className="shell page">
      <header className="page-heading">
        <h1>Запись на звонок</h1>
        {catalog && (
          <dl className="profile">
            <div>
              <dt>Владелец календаря</dt>
              <dd>{catalog.owner.displayName}</dd>
            </div>
            <div>
              <dt>Часовой пояс</dt>
              <dd>{catalog.owner.timeZone}</dd>
            </div>
          </dl>
        )}
      </header>
      {failed && <p role="alert">Не удалось загрузить каталог. Обновите страницу.</p>}
      {!catalog && !failed && <p role="status">Загружаем каталог…</p>}
      {catalog &&
        (selectedEvent ? (
          <SlotCalendar
            key={selectedEvent.id}
            event={selectedEvent}
            owner={catalog.owner}
            onBack={() => setSelectedEvent(undefined)}
          />
        ) : (
          <>
            <BookingSteps current={1} />
            <section aria-labelledby="event-types" className="panel flow">
              <h2 id="event-types">Выберите тип встречи</h2>
              {catalog.eventTypes.length === 0 && (
                <p>Пока нет типов встреч для записи. Загляните позже.</p>
              )}
              <ul>
                {catalog.eventTypes.map((event) => (
                  <li key={event.id} className="event-row selectable">
                    <div>
                      <h3>
                        <button type="button" onClick={() => setSelectedEvent(event)}>
                          {event.title}
                        </button>
                      </h3>
                      {event.description && <p>{event.description}</p>}
                    </div>
                    <span className="duration">
                      <Clock3 size={15} aria-hidden="true" />
                      {event.durationMinutes} мин
                    </span>
                    <ChevronRight className="event-arrow" aria-hidden="true" size={20} />
                  </li>
                ))}
              </ul>
            </section>
          </>
        ))}
    </main>
  );
}
