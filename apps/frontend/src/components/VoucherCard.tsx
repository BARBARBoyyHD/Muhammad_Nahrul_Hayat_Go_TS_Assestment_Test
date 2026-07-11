interface VoucherCardProps {
  label: string;
  seat: string;
  crewId: string;
}

export default function VoucherCard({ label, seat, crewId }: VoucherCardProps) {
  return (
    <div className="bg-white rounded-lg shadow-lg overflow-hidden border border-outline-variant">
      <div className="voucher-perforation h-4 w-full bg-surface-container-high" />
      <div className="p-6 space-y-4">
        <p className="text-label-caps font-label-caps text-on-surface-variant uppercase">{label}</p>
        <div className="flex items-baseline gap-2">
          <span className="text-label-caps font-label-caps text-on-surface-variant">SEAT:</span>
          <span className="text-4xl font-data-mono font-bold text-primary">{seat}</span>
        </div>
        <div className="pt-4 border-t border-outline-variant flex justify-between items-end">
          <div>
            <p className="text-xs text-on-surface-variant uppercase">Issued To</p>
            <p className="text-body-sm font-bold">#{crewId}</p>
          </div>
          <span className="material-symbols-outlined text-primary/30 text-4xl">qr_code_2</span>
        </div>
      </div>
    </div>
  );
}
