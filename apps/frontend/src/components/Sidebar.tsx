export default function Sidebar() {
  return (
    <aside className="bg-secondary-container h-full w-64 hidden md:flex flex-col shrink-0">
      <div className="p-6">
        <h2 className="text-label-caps font-label-caps text-on-secondary-container uppercase opacity-60 mb-2">Crew Ops</h2>
        <p className="text-body-sm font-body-sm text-on-secondary-container">Voucher System</p>
      </div>
      <nav className="flex-1 px-4 space-y-2">
        <button className="flex items-center gap-3 w-full px-4 py-3 bg-primary-container text-on-primary-container rounded-lg scale-95 transition-transform">
          <span className="material-symbols-outlined">confirmation_number</span>
          <span className="text-label-caps font-label-caps">Generator</span>
        </button>
        <button className="flex items-center gap-3 w-full px-4 py-3 text-on-secondary-container hover:bg-surface-container-highest transition-colors rounded-lg">
          <span className="material-symbols-outlined">history</span>
          <span className="text-label-caps font-label-caps">History</span>
        </button>
        <button className="flex items-center gap-3 w-full px-4 py-3 text-on-secondary-container hover:bg-surface-container-highest transition-colors rounded-lg">
          <span className="material-symbols-outlined">flight</span>
          <span className="text-label-caps font-label-caps">Fleet List</span>
        </button>
        <button className="flex items-center gap-3 w-full px-4 py-3 text-on-secondary-container hover:bg-surface-container-highest transition-colors rounded-lg">
          <span className="material-symbols-outlined">help</span>
          <span className="text-label-caps font-label-caps">Support</span>
        </button>
      </nav>
      <div className="p-4 mt-auto">
        <div className="bg-surface-container-highest p-4 rounded-xl flex items-center gap-3">
          <div className="w-10 h-10 rounded-full bg-primary-fixed flex items-center justify-center text-on-primary-fixed font-bold">JD</div>
          <div className="overflow-hidden">
            <p className="text-body-sm font-bold truncate text-on-surface">Captain Doe</p>
            <p className="text-xs text-on-surface-variant truncate">Crew #88412</p>
          </div>
        </div>
      </div>
    </aside>
  );
}
