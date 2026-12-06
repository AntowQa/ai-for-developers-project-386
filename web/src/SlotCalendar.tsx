import { useEffect, useState } from "react";
import type { components } from "@/gen/schema";
import { getSlots } from "@/gen/sdk";
import { BookingForm, MeetingTime, type GuestDetails } from "./BookingForm";

type Availability = components["schemas"]["Availability"];
type Slot = components["schemas"]["Slot"];
type EventType = components["schemas"]["EventType"];

const choiceStyle =
  "rounded-md border px-3 py-2 text-sm enabled:hover:border-primary aria-pressed:bg-primary aria-pressed:text-primary-foreground disabled:opacity-40";

function calendarDays({ fromDate, throughDate, slots, timeZone }: Availability) {
  const localDate = new Intl.DateTimeFormat("sv-SE", {
    timeZone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  });
  const days = new Map<string, Slot[]>();
  const day = new Date(fromDate + "T00:00:00Z");
  const end = new Date(throughDate + "T00:00:00Z");
  for (; day <= end; day.setUTCDate(day.getUTCDate() + 1)) {
    days.set(day.toISOString().slice(0, 10), []);
  }
  for (const slot of slots) {
    days.get(localDate.format(new Date(slot.startsAt)))?.push(slot);
  }
  return days;
}

const dateLabel = new Intl.DateTimeFormat("ru-RU", {
  timeZone: "UTC",
  day: "numeric",
  month: "long",
});
const weekday = new Intl.DateTimeFormat("ru-RU", { timeZone: "UTC", weekday: "short" });

export function SlotCalendar({
  event,
  owner,
  onBack,
}: {
  event: EventType;
  owner: components["schemas"]["Owner"];
  onBack: () => void;
}) {
  const [calendar, setCalendar] = useState<Availability>();
  const [failed, setFailed] = useState(false);
  const [chosenDate, setChosenDate] = useState("");
  const [chosenSlot, setChosenSlot] = useState<Slot>();
  const [guest, setGuest] = useState<GuestDetails>({ guestName: "", guestEmail: "" });
  const [confirmation, setConfirmation] = useState<components["schemas"]["BookingConfirmation"]>();
  const [notice, setNotice] = useState("");
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      try {
        const { data } = await getSlots({
          params: { path: { id: event.id } },
          signal: controller.signal,
        });
        if (controller.signal.aborted) return;
        if (data) setCalendar(data);
        else setFailed(true);
      } catch {
        if (!controller.signal.aborted) setFailed(true);
      }
    }
    void load();
    return () => controller.abort();
  }, [event.id, revision]);

  if (confirmation) {
    return (
      <section className="space-y-3" aria-labelledby="confirmed">
        <h2 id="confirmed" className="text-2xl font-semibold">
          Запись подтверждена
        </h2>
        <p>{confirmation.eventTypeTitle}</p>
        <MeetingTime slot={confirmation} timeZone={confirmation.timeZone} />
      </section>
    );
  }
  if (chosenSlot) {
    return (
      <BookingForm
        event={event}
        slot={chosenSlot}
        owner={owner}
        guest={guest}
        onChange={setGuest}
        onBack={() => setChosenSlot(undefined)}
        onConfirmed={setConfirmation}
        onUnavailable={(message) => {
          setChosenSlot(undefined);
          setNotice(message);
          setCalendar(undefined);
          setFailed(false);
          setRevision((value) => value + 1);
        }}
      />
    );
  }

  const days = calendar && calendarDays(calendar);
  const timeLabel = new Intl.DateTimeFormat("ru-RU", {
    timeZone: calendar?.timeZone,
    hour: "2-digit",
    minute: "2-digit",
  });
  return (
    <section className="space-y-5" aria-labelledby="calendar-title">
      <button type="button" className="text-sm underline underline-offset-4" onClick={onBack}>
        Вернуться к типам встреч
      </button>
      <h2 id="calendar-title" className="text-xl font-semibold">
        {event.title} · {event.durationMinutes} мин
      </h2>
      {failed && <p role="alert">Не удалось загрузить календарь. Обновите страницу.</p>}
      {notice && <p role="alert">{notice}</p>}
      {!calendar && !failed && <p role="status">Загружаем календарь…</p>}
      {calendar && days && (
        <>
          <fieldset className="space-y-3">
            <legend className="font-medium">Дата встречи</legend>
            <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
              {Array.from(days, ([key, slots]) => {
                const date = new Date(key + "T00:00:00Z");
                return (
                  <button
                    key={key}
                    type="button"
                    disabled={!slots.length}
                    className={choiceStyle}
                    aria-pressed={key === chosenDate}
                    onClick={() => {
                      setChosenDate(key);
                      setChosenSlot(undefined);
                    }}
                  >
                    {dateLabel.format(date)}, {weekday.format(date)}
                  </button>
                );
              })}
            </div>
          </fieldset>
          {calendar.slots.length === 0 && <p>В ближайшие две недели свободного времени нет.</p>}
          {chosenDate && (
            <fieldset className="space-y-3">
              <legend className="font-medium">Время начала по Москве</legend>
              <div className="flex flex-wrap gap-2">
                {days.get(chosenDate)?.map((slot) => (
                  <button
                    key={slot.startsAt}
                    type="button"
                    className={choiceStyle}
                    onClick={() => {
                      setNotice("");
                      setChosenSlot(slot);
                    }}
                  >
                    {timeLabel.format(new Date(slot.startsAt))}
                  </button>
                ))}
              </div>
            </fieldset>
          )}
        </>
      )}
    </section>
  );
}
