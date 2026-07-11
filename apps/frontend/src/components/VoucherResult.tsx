import { useEffect, useState } from "react";
import VoucherCard from "./VoucherCard";

interface VoucherResultProps {
  seats: string[];
  crewId: string;
  onReset: () => void;
}

export default function VoucherResult({ seats, crewId, onReset }: VoucherResultProps) {
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    const timer = setTimeout(() => setVisible(true), 50);
    return () => clearTimeout(timer);
  }, []);

  return (
    <section
      className={`transition-all duration-500 ${visible ? "opacity-100 translate-y-0" : "opacity-0 translate-y-10"}`}
    >
      <div className="bg-surface-container-high rounded-xl p-8 border-2 border-dashed border-primary/20 relative overflow-hidden">
        <div className="flex items-center gap-3 mb-8 bg-emerald-50 text-emerald-800 p-4 rounded-lg border border-emerald-200">
          <span className="material-symbols-outlined">check_circle</span>
          <span className="font-bold">VOUCHERS GENERATED SUCCESSFULLY</span>
        </div>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6 relative z-10">
          <VoucherCard label="Voucher 01" seat={seats[0]} crewId={crewId} />
          <VoucherCard label="Voucher 02" seat={seats[1]} crewId={crewId} />
          <VoucherCard label="Voucher 03" seat={seats[2]} crewId={crewId} />
        </div>
        <div className="mt-8 flex justify-center">
          <button
            className="text-label-caps font-label-caps text-primary border-b border-primary hover:opacity-70 transition-opacity"
            onClick={onReset}
            type="button"
          >
            GENERATE NEW BATCH
          </button>
        </div>
      </div>
    </section>
  );
}
