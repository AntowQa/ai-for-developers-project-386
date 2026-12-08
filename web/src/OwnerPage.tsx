import { useRef, useState, type FormEvent } from "react";
import { CalendarDays, Clock3, Shuffle } from "lucide-react";
import { v4 as uuidv4 } from "uuid";
import { useCatalog } from "./useCatalog";
import { createEventType } from "@/gen/sdk";

export function OwnerPage() {
  const { catalog, failed: loadFailed, setCatalog } = useCatalog();
  const types = catalog?.eventTypes;
  const [error, setError] = useState("");
  const [created, setCreated] = useState("");
  const [saving, setSaving] = useState(false);
  const idInput = useRef<HTMLInputElement>(null);

  function generateId() {
    const input = idInput.current;
    if (input) {
      input.value = uuidv4();
      setError("");
      setCreated("");
      input.focus();
      input.select();
    }
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const values = new FormData(form);
    const description = String(values.get("description") ?? "").trim();
    setError("");
    setCreated("");
    setSaving(true);
    try {
      const { data, error } = await createEventType({
        body: {
          id: String(values.get("id")),
          title: String(values.get("title")).trim(),
          durationMinutes: Number(values.get("durationMinutes")),
          ...(description && { description }),
        },
      });
      if (data) {
        setCatalog(
          (current) => current && { ...current, eventTypes: [...current.eventTypes, data] },
        );
        form.reset();
        setCreated(data.title);
      } else if (error?.code === "event_type_id_conflict") {
        setError("Этот ID встречи уже занят");
      } else {
        setError(error?.message ?? "Не удалось создать встречу. Попробуйте ещё раз.");
      }
    } catch {
      setError("Не удалось создать встречу. Попробуйте ещё раз.");
    } finally {
      setSaving(false);
    }
  }

  return (
    <main className="shell page">
      <header className="page-heading">
        <h1>Панель владельца</h1>
        <a href="/owner/bookings" className="action-link">
          <CalendarDays size={18} aria-hidden="true" />
          Предстоящие встречи
        </a>
      </header>
      <div className="split-layout">
        <section aria-labelledby="create-type" className="panel flow">
          <h2 id="create-type">Новая встреча</h2>
          <form onSubmit={submit} className="form-fields">
            <div>
              <div className="event-id-heading">
                <label htmlFor="event-type-id" className="text-sm font-medium">
                  ID встречи
                </label>
                <button
                  type="button"
                  className="generate-id"
                  disabled={saving}
                  onClick={generateId}
                >
                  <Shuffle size={16} aria-hidden="true" />
                  Сгенерировать UUID
                </button>
              </div>
              <input
                ref={idInput}
                id="event-type-id"
                name="id"
                required
                maxLength={64}
                pattern="[A-Za-z0-9_\-]{1,64}"
                aria-describedby="event-id-hint"
                className="field"
              />
            </div>
            <p id="event-id-hint" className="field-hint">
              До 64 символов: латинские буквы, цифры, дефис и подчёркивание.
            </p>
            <label className="text-sm font-medium">
              Название
              <input name="title" required pattern=".*\S.*" className="field" />
            </label>
            <label className="text-sm font-medium">
              Длительность, мин
              <input
                name="durationMinutes"
                type="number"
                inputMode="numeric"
                aria-describedby="duration-hint"
                min="1"
                max="540"
                step="1"
                required
                className="field"
              />
            </label>
            <p id="duration-hint" className="field-hint">
              От 1 до 540 минут.
            </p>
            <label className="text-sm font-medium">
              Описание (необязательно)
              <textarea name="description" rows={3} className="field" />
            </label>
            {error && <p role="alert">{error}</p>}
            {created && <p role="status">Встреча «{created}» добавлена в каталог.</p>}
            <button type="submit" disabled={saving || !types} className="button">
              {saving ? "Сохраняем…" : "Создать встречу"}
            </button>
          </form>
        </section>
        <section aria-labelledby="owner-types" className="panel flow">
          <h2 id="owner-types">Каталог встреч</h2>
          {loadFailed && <p role="alert">Не удалось загрузить каталог. Обновите страницу.</p>}
          {!types && !loadFailed && <p role="status">Загружаем каталог…</p>}
          {types?.length === 0 && <p>В каталоге пока нет встреч.</p>}
          {types && (
            <ul>
              {types.map((type) => (
                <li key={type.id} className="owner-event">
                  <h3 className="text-lg font-medium">{type.title}</h3>
                  <span className="duration">
                    <Clock3 size={15} aria-hidden="true" />
                    {type.durationMinutes} мин
                  </span>
                  <small>ID: {type.id}</small>
                  {type.description && <p>{type.description}</p>}
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>
    </main>
  );
}
