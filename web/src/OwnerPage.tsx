import { useState, type FormEvent } from "react";
import { CalendarDays, Clock3 } from "lucide-react";
import { useCatalog } from "./useCatalog";
import { createEventType } from "@/gen/sdk";

export function OwnerPage() {
  const { catalog, failed: loadFailed, setCatalog } = useCatalog();
  const types = catalog?.eventTypes;
  const [error, setError] = useState("");
  const [created, setCreated] = useState("");
  const [saving, setSaving] = useState(false);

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
      } else {
        setError(error?.message ?? "Не удалось создать тип встречи. Попробуйте ещё раз.");
      }
    } catch {
      setError("Не удалось создать тип встречи. Попробуйте ещё раз.");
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
          <h2 id="create-type">Новый тип встречи</h2>
          <form onSubmit={submit} className="form-fields">
            <label className="text-sm font-medium">
              ID типа встречи
              <input
                name="id"
                required
                maxLength={64}
                pattern="[A-Za-z0-9_\-]{1,64}"
                aria-describedby="event-id-hint"
                className="field"
              />
            </label>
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
            {created && <p role="status">Тип встречи «{created}» добавлен в каталог.</p>}
            <button type="submit" disabled={saving || !types} className="button">
              {saving ? "Сохраняем…" : "Создать тип встречи"}
            </button>
          </form>
        </section>
        <section aria-labelledby="owner-types" className="panel flow">
          <h2 id="owner-types">Типы встреч</h2>
          {loadFailed && <p role="alert">Не удалось загрузить каталог. Обновите страницу.</p>}
          {!types && !loadFailed && <p role="status">Загружаем каталог…</p>}
          {types?.length === 0 && <p>Пока нет типов встреч.</p>}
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
