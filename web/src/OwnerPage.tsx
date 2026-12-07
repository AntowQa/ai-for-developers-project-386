import { useEffect, useState, type FormEvent } from "react";
import type { components } from "@/gen/schema";
import { createEventType, getEventTypes } from "@/gen/sdk";

type EventType = components["schemas"]["EventType"];
const inputStyle = "mt-1 block w-full rounded-md border bg-background px-3 py-2 font-normal";

export function OwnerPage() {
  const [types, setTypes] = useState<EventType[]>();
  const [loadFailed, setLoadFailed] = useState(false);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      try {
        const { data } = await getEventTypes({ signal: controller.signal });
        if (controller.signal.aborted) return;
        if (data) setTypes(data.eventTypes);
        else setLoadFailed(true);
      } catch {
        if (!controller.signal.aborted) setLoadFailed(true);
      }
    }
    void load();
    return () => controller.abort();
  }, []);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const values = new FormData(form);
    const description = String(values.get("description") ?? "").trim();
    setError("");
    setSaving(true);
    try {
      const { data, error } = await createEventType({
        body: {
          title: String(values.get("title")).trim(),
          durationMinutes: Number(values.get("durationMinutes")),
          ...(description && { description }),
        },
      });
      if (data) {
        setTypes((types) => [...(types ?? []), data]);
        form.reset();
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
    <main className="mx-auto max-w-2xl space-y-8 px-6 py-10 sm:py-16">
      <header className="space-y-4">
        <a href="/" className="text-sm underline underline-offset-4">
          На главную
        </a>
        <h1 className="text-3xl font-semibold tracking-tight">Панель владельца</h1>
        <a href="/owner/bookings" className="inline-block underline underline-offset-4">
          Предстоящие встречи
        </a>
      </header>
      <section aria-labelledby="create-type" className="space-y-4">
        <h2 id="create-type" className="text-xl font-semibold">
          Новый тип встречи
        </h2>
        <form onSubmit={submit} className="grid gap-4 rounded-lg border p-5">
          <label className="text-sm font-medium">
            Название
            <input name="title" required pattern=".*\S.*" className={inputStyle} />
          </label>
          <label className="text-sm font-medium">
            Длительность, мин
            <input
              name="durationMinutes"
              type="number"
              min="1"
              max="540"
              step="1"
              required
              className={inputStyle}
            />
          </label>
          <label className="text-sm font-medium">
            Описание (необязательно)
            <textarea name="description" rows={3} className={inputStyle} />
          </label>
          {error && <p role="alert">{error}</p>}
          <button
            type="submit"
            disabled={saving || !types}
            className="min-h-11 justify-self-start rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground disabled:opacity-50"
          >
            {saving ? "Сохраняем…" : "Создать тип встречи"}
          </button>
        </form>
      </section>
      <section aria-labelledby="owner-types" className="space-y-4">
        <h2 id="owner-types" className="text-xl font-semibold">
          Типы встреч
        </h2>
        {loadFailed && <p role="alert">Не удалось загрузить каталог. Обновите страницу.</p>}
        {!types && !loadFailed && <p role="status">Загружаем каталог…</p>}
        {types?.length === 0 && <p>Пока нет типов встреч.</p>}
        {types && (
          <ul className="grid gap-3">
            {types.map((type) => (
              <li key={type.id} className="space-y-2 rounded-lg border p-5">
                <h3 className="text-lg font-medium">{type.title}</h3>
                <p className="text-sm text-muted-foreground">{type.durationMinutes} мин</p>
                {type.description && <p>{type.description}</p>}
              </li>
            ))}
          </ul>
        )}
      </section>
    </main>
  );
}
