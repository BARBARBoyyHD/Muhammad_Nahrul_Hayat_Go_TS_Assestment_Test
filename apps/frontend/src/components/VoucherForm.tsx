import { useState, type FormEvent } from "react";
import { AIRCRAFT_TYPES } from "../config/constants";
import type { GenerateRequest } from "../types/voucher";

interface VoucherFormProps {
  onSubmit: (data: GenerateRequest) => void;
  isLoading: boolean;
}

interface FormFields {
  name: string;
  id: string;
  flightNumber: string;
  date: string;
  aircraft: string;
}

const EMPTY_FORM: FormFields = { name: "", id: "", flightNumber: "", date: "", aircraft: "" };

export default function VoucherForm({ onSubmit, isLoading }: VoucherFormProps) {
  const [fields, setFields] = useState<FormFields>(EMPTY_FORM);
  const [errors, setErrors] = useState<Partial<Record<keyof FormFields, boolean>>>({});

  function handleChange(e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) {
    const { name, value } = e.target;
    setFields((prev) => ({ ...prev, [name]: value }));
    setErrors((prev) => ({ ...prev, [name]: false }));
  }

  function handleSubmit(e: FormEvent) {
    e.preventDefault();

    const newErrors: Partial<Record<keyof FormFields, boolean>> = {};
    for (const key of Object.keys(fields) as (keyof FormFields)[]) {
      if (!fields[key]) {
        newErrors[key] = true;
      }
    }

    if (Object.keys(newErrors).length > 0) {
      setErrors(newErrors);
      return;
    }

    setErrors({});
    onSubmit(fields);
    setFields(EMPTY_FORM);
  }

  return (
    <section className="bg-white p-8 rounded-xl border border-outline-variant shadow-sm">
      <div className="mb-8">
        <h1 className="text-headline-lg-mobile md:text-headline-lg font-headline-lg text-primary mb-2">Voucher Generator</h1>
        <p className="text-on-surface-variant">Complete the flight details to generate seat assignment vouchers for authorized crew personnel.</p>
      </div>
      <form className="space-y-6" onSubmit={handleSubmit}>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          <FieldWrapper label="Crew Name" error={errors.name} htmlFor="name">
            <input
              className={`w-full bg-white border ${errors.name ? "border-error" : "border-outline-variant"} px-4 py-3 focus:outline-none focus:ring-2 focus:ring-primary-container transition-all`}
              id="name"
              name="name"
              placeholder="Full Name"
              type="text"
              value={fields.name}
              onChange={handleChange}
            />
          </FieldWrapper>
          <FieldWrapper label="Crew ID" error={errors.id} htmlFor="id">
            <input
              className={`w-full bg-white border ${errors.id ? "border-error" : "border-outline-variant"} px-4 py-3 focus:outline-none focus:ring-2 focus:ring-primary-container transition-all`}
              id="id"
              name="id"
              placeholder="ID Number"
              type="text"
              value={fields.id}
              onChange={handleChange}
            />
          </FieldWrapper>
          <FieldWrapper label="Flight Number" error={errors.flightNumber} htmlFor="flightNumber">
            <input
              className={`w-full bg-white border ${errors.flightNumber ? "border-error" : "border-outline-variant"} px-4 py-3 focus:outline-none focus:ring-2 focus:ring-primary-container transition-all`}
              id="flightNumber"
              name="flightNumber"
              placeholder="e.g., GA102"
              type="text"
              value={fields.flightNumber}
              onChange={handleChange}
            />
          </FieldWrapper>
          <FieldWrapper label="Flight Date" error={errors.date} htmlFor="date">
            <input
              className={`w-full bg-white border ${errors.date ? "border-error" : "border-outline-variant"} px-4 py-3 focus:outline-none focus:ring-2 focus:ring-primary-container transition-all`}
              id="date"
              name="date"
              type="date"
              value={fields.date}
              onChange={handleChange}
            />
          </FieldWrapper>
          <div className="flex flex-col gap-2 md:col-span-2">
            <FieldWrapper label="Aircraft Type" error={errors.aircraft} htmlFor="aircraft">
              <div className="relative">
                <select
                  className={`w-full bg-white border ${errors.aircraft ? "border-error" : "border-outline-variant"} px-4 py-3 appearance-none focus:outline-none focus:ring-2 focus:ring-primary-container transition-all cursor-pointer`}
                  id="aircraft"
                  name="aircraft"
                  value={fields.aircraft}
                  onChange={handleChange}
                >
                  <option disabled value="">Select Aircraft</option>
                  {AIRCRAFT_TYPES.map((t) => (
                    <option key={t.value} value={t.value}>{t.label}</option>
                  ))}
                </select>
                <span className="material-symbols-outlined absolute right-4 top-1/2 -translate-y-1/2 pointer-events-none text-primary">expand_more</span>
              </div>
            </FieldWrapper>
          </div>
        </div>
        <div className="pt-4">
          <button
            className="w-full md:w-auto bg-primary text-on-primary px-10 py-4 font-bold rounded-lg shadow-md hover:opacity-90 active:scale-[0.98] transition-all flex items-center justify-center gap-2 disabled:opacity-50 disabled:cursor-not-allowed disabled:active:scale-100"
            type="submit"
            disabled={isLoading}
          >
            <span className="material-symbols-outlined">auto_awesome</span>
            {isLoading ? "GENERATING..." : "GENERATE VOUCHERS"}
          </button>
        </div>
      </form>
    </section>
  );
}

function FieldWrapper({ label, error, htmlFor, children }: { label: string; error?: boolean; htmlFor: string; children: React.ReactNode }) {
  return (
    <div className="flex flex-col gap-2">
      <label className="text-label-caps font-label-caps text-on-surface-variant uppercase" htmlFor={htmlFor}>{label}</label>
      {children}
      {error && <p className="text-error text-body-sm">This field is required</p>}
    </div>
  );
}
