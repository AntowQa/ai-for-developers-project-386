import { Check } from "lucide-react";

const steps = ["Тип встречи", "Дата и время", "Контакты"];

export function BookingSteps({ current }: { current: 1 | 2 | 3 }) {
  return (
    <ol aria-label="Шаги записи" className="booking-steps">
      {steps.map((label, index) => {
        const step = index + 1;
        return (
          <li
            key={label}
            aria-current={step === current ? "step" : undefined}
            className={step < current ? "done" : ""}
          >
            <span className="step-number" aria-hidden="true">
              {step < current ? <Check size={14} /> : step}
            </span>
            {label}
          </li>
        );
      })}
    </ol>
  );
}
