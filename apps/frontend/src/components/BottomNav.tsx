export default function BottomNav() {
  return (
    <nav className="bg-surface border-t border-outline-variant fixed bottom-0 left-0 w-full z-50 flex justify-around items-center h-16 md:hidden">
      <button className="flex flex-col items-center justify-center text-primary font-bold scale-90 transition-all">
        <span className="material-symbols-outlined" data-weight="fill">confirmation_number</span>
        <span className="text-label-caps font-label-caps">Voucher</span>
      </button>
      <button className="flex flex-col items-center justify-center text-on-surface-variant transition-all">
        <span className="material-symbols-outlined">receipt_long</span>
        <span className="text-label-caps font-label-caps">History</span>
      </button>
      <button className="flex flex-col items-center justify-center text-on-surface-variant transition-all">
        <span className="material-symbols-outlined">person</span>
        <span className="text-label-caps font-label-caps">Profile</span>
      </button>
    </nav>
  );
}
