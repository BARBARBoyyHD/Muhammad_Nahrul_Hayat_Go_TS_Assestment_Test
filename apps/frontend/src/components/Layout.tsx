import type { ReactNode } from "react";
import TopAppBar from "./TopAppBar";
import Sidebar from "./Sidebar";
import BottomNav from "./BottomNav";

interface LayoutProps {
  children: ReactNode;
}

export default function Layout({ children }: LayoutProps) {
  return (
    <div className="bg-background text-on-background font-body-lg overflow-hidden h-screen flex flex-col">
      <TopAppBar />
      <div className="flex flex-1 overflow-hidden">
        <Sidebar />
        <main className="flex-1 overflow-y-auto p-margin-mobile md:p-margin-desktop bg-surface-container-low hide-scrollbar">
          <div className="max-w-4xl mx-auto space-y-8 pb-20 md:pb-8">
            {children}
          </div>
        </main>
      </div>
      <BottomNav />
    </div>
  );
}
