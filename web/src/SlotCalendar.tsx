import { useEffect, useState } from "react";
import type { components } from "@/gen/schema";
import { getSlots } from "@/gen/sdk";
import { ArrowLeft, CircleCheck } from "lucide-react";
import { BookingSteps } from "./BookingSteps";
import { BookingForm, MeetingTime, type GuestDetails } from "./BookingForm";

type Availability = components["schemas"]["Availability"];
type Slot = components["schemas"]["Slot"];
type EventType = components["schemas"]["EventType"];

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
const shortDate = new Intl.DateTimeFormat("ru-RU", {
  timeZone: "UTC",
  month: "short",
  day: "numeric",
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
    if (confirmation) return;
    let active: AbortController | undefined;
    let timer: number | undefined;

    function cancel() {
      active?.abort();
      window.clearTimeout(timer);
    }
    async function load() {
      cancel();
      setCalendar(undefined);
      setFailed(false);
      if (document.hidden) return;
      const controller = new AbortController();
      active = controller;
      const requestedAt = performance.now();
      try {
        const { data, response } = await getSlots({
          params: { path: { id: event.id } },
          signal: controller.signal,
        });
        if (controller.signal.aborted) return;
        const lifetime = response.headers.get("Booking-Refresh-After-Ms");
        if (!data || lifetime === null || !Number.isFinite(Number(lifetime))) {
          setFailed(true);
          return;
        }
        // Count request latency against the server's validity interval.
        const remaining = Number(lifetime) - (performance.now() - requestedAt);
        if (remaining > 0) setCalendar(data);
        timer = window.setTimeout(load, Math.max(0, remaining));
      } catch {
        if (!controller.signal.aborted) setFailed(true);
      }
    }
    void load();
    window.addEventListener("focus", load);
    document.addEventListener("visibilitychange", load);
    return () => {
      cancel();
      window.removeEventListener("focus", load);
      document.removeEventListener("visibilitychange", load);
    };
  }, [event.id, revision, confirmation]);

  if (confirmation) {
    return (
      <section className="panel flow confirmation" aria-labelledby="confirmed">
        <CircleCheck size={40} aria-hidden="true" />
        <h2 id="confirmed" tabIndex={-1} ref={(node) => node?.focus()}>
          Запись подтверждена
        </h2>
        <p>{confirmation.eventTypeTitle}</p>
        <MeetingTime slot={confirmation} timeZone={confirmation.timeZone} />
        <a className="text-link" href="/">
          Вернуться на главную
        </a>
      </section>
    );
  }
  if (chosenSlot) {
    let availabilityMessage = "";
    if (failed)
      availabilityMessage = "Не удалось проверить доступность времени. Обновите страницу.";
    else if (!calendar) availabilityMessage = "Проверяем доступность времени…";
    else if (!calendar.slots.some((slot) => slot.startsAt === chosenSlot.startsAt))
      availabilityMessage = "Это время больше недоступно. Выберите другой слот.";
    return (
      <BookingForm
        event={event}
        slot={chosenSlot}
        owner={owner}
        guest={guest}
        availabilityMessage={availabilityMessage}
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
    <>
      <BookingSteps current={2} />
      <section className="panel flow" aria-labelledby="calendar-title">
        <button type="button" className="back-link" onClick={onBack}>
          <ArrowLeft size={16} aria-hidden="true" /> Вернуться к выбору встречи
        </button>
        <div>
          <h2 id="calendar-title">Выберите дату и время</h2>
          <p className="subtle">
            {event.title}, {event.durationMinutes} мин
          </p>
        </div>
        {failed && <p role="alert">Не удалось загрузить календарь. Обновите страницу.</p>}
        {notice && <p role="alert">{notice}</p>}
        {!calendar && !failed && <p role="status">Загружаем календарь…</p>}
        {calendar && days && (
          <div className="calendar-layout">
            <fieldset className="space-y-3">
              <legend>Дата встречи</legend>
              <div className="days-grid">
                {Array.from(days, ([key, slots]) => {
                  const date = new Date(key + "T00:00:00Z");
                  return (
                    <button
                      key={key}
                      type="button"
                      disabled={!slots.length}
                      className="day-choice"
                      aria-label={dateLabel.format(date) + ", " + weekday.format(date)}
                      aria-pressed={key === chosenDate}
                      onClick={() => {
                        setChosenDate(key);
                        setChosenSlot(undefined);
                      }}
                    >
                      <span>{weekday.format(date)}</span>
                      <b>{shortDate.format(date)}</b>
                    </button>
                  );
                })}
              </div>
            </fieldset>
            {calendar.slots.length === 0 && <p>В ближайшие две недели свободного времени нет.</p>}
            {calendar.slots.length > 0 && !days.get(chosenDate)?.length && (
              <p className="time-hint">Выберите доступную дату, чтобы увидеть время начала.</p>
            )}
            {!!days.get(chosenDate)?.length && (
              <fieldset className="space-y-3">
                <legend>Время начала по Москве</legend>
                <p className="subtle">{dateLabel.format(new Date(chosenDate + "T00:00:00Z"))}</p>
                <div className="times-grid">
                  {days.get(chosenDate)?.map((slot) => (
                    <button
                      key={slot.startsAt}
                      type="button"
                      className="time-choice"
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
          </div>
        )}
      </section>
    </>
  );
}
