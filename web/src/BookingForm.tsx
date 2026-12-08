import { useState, type FormEvent } from "react";
import { ArrowLeft } from "lucide-react";
import { BookingSteps } from "./BookingSteps";
import { createBooking } from "@/gen/sdk";
import type { components } from "@/gen/schema";

type Models = components["schemas"];
export type GuestDetails = Pick<
  Models["CreateBookingRequest"],
  "guestName" | "guestEmail" | "comment"
>;

type Props = {
  event: Models["EventType"];
  slot: Models["Slot"];
  owner: Models["Owner"];
  guest: GuestDetails;
  availabilityMessage: string;
  onChange: (guest: GuestDetails) => void;
  onBack: () => void;
  onUnavailable: (message: string) => void;
  onConfirmed: (booking: Models["BookingConfirmation"]) => void;
};

export function MeetingTime({ slot, timeZone }: { slot: Models["Slot"]; timeZone: string }) {
  const date = new Intl.DateTimeFormat("ru-RU", { timeZone, dateStyle: "long" });
  const time = new Intl.DateTimeFormat("ru-RU", { timeZone, hour: "2-digit", minute: "2-digit" });
  return (
    <p>
      {date.format(new Date(slot.startsAt))},{" "}
      <strong>
        {time.format(new Date(slot.startsAt))}–{time.format(new Date(slot.endsAt))}
      </strong>{" "}
      ({timeZone})
    </p>
  );
}

export function BookingForm({
  event,
  slot,
  owner,
  guest,
  availabilityMessage,
  onChange,
  onBack,
  onUnavailable,
  onConfirmed,
}: Props) {
  const [pending, setPending] = useState(false);
  const [failure, setFailure] = useState("");

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (pending || availabilityMessage) return;
    setPending(true);
    setFailure("");
    try {
      const { data, error } = await createBooking({
        body: { eventTypeId: event.id, startsAt: slot.startsAt, ...guest },
      });
      if (data) onConfirmed(data);
      else if (error?.code === "slot_conflict" || error?.code === "invalid_slot")
        onUnavailable(error.message);
      else if (error?.code === "event_type_not_found") setFailure("Встреча не найдена.");
      else if (error?.code === "invalid_field" && error.field === "eventTypeId")
        setFailure("Выберите встречу.");
      else setFailure(error?.message ?? "Не удалось подтвердить запись.");
    } catch {
      setFailure("Не удалось получить подтверждение. Проверьте соединение и попробуйте ещё раз.");
    } finally {
      setPending(false);
    }
  }

  return (
    <>
      <BookingSteps current={3} />
      <section className="panel flow" aria-labelledby="guest-heading">
        <button type="button" disabled={pending} onClick={onBack} className="back-link">
          <ArrowLeft size={16} aria-hidden="true" /> Назад к выбору времени
        </button>
        <div className="split-layout">
          <div className="meeting-summary flow">
            <h2>{event.title}</h2>
            <p>
              {owner.displayName}, {event.durationMinutes} мин
            </p>
            <MeetingTime slot={slot} timeZone={owner.timeZone} />
          </div>
          <form onSubmit={submit}>
            <fieldset disabled={pending} className="form-fields">
              <legend id="guest-heading">Ваши контакты</legend>
              <label className="block">
                Имя
                <input
                  className="field"
                  autoComplete="name"
                  required
                  value={guest.guestName}
                  onChange={(e) => onChange({ ...guest, guestName: e.target.value })}
                />
              </label>
              <label className="block">
                Email
                <input
                  className="field"
                  type="email"
                  autoComplete="email"
                  required
                  value={guest.guestEmail}
                  onChange={(e) => onChange({ ...guest, guestEmail: e.target.value })}
                />
              </label>
              <label className="block">
                Комментарий (по желанию)
                <textarea
                  className="field"
                  rows={3}
                  value={guest.comment ?? ""}
                  onChange={(e) => onChange({ ...guest, comment: e.target.value })}
                />
              </label>
              {availabilityMessage && <p role="status">{availabilityMessage}</p>}
              {failure && (
                <p role="alert" className="text-destructive">
                  {failure}
                </p>
              )}
              <button type="submit" disabled={!!availabilityMessage} className="button">
                {pending ? "Подтверждаем…" : "Подтвердить"}
              </button>
            </fieldset>
          </form>
        </div>
      </section>
    </>
  );
}
