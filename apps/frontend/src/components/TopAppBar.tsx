export default function TopAppBar() {
  return (
    <header className="bg-surface border-b border-outline-variant flex justify-between items-center w-full px-margin-mobile md:px-margin-desktop h-16 z-50 shrink-0">
      <div className="flex items-center gap-4">
        <span className="text-headline-md font-headline-md font-bold text-primary">AeroVoucher</span>
      </div>
      <div className="flex items-center gap-4">
        <button className="p-2 rounded-full hover:bg-surface-container-low transition-colors text-on-surface-variant" type="button">
          <span className="material-symbols-outlined">account_circle</span>
        </button>
        <button className="p-2 rounded-full hover:bg-surface-container-low transition-colors text-on-surface-variant" type="button">
          <span className="material-symbols-outlined">settings</span>
        </button>
      </div>
    </header>
  );
}
