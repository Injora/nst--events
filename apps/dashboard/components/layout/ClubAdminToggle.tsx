'use client';

import React from 'react';
import { useClubAdmin } from './ClubAdminProvider';
import { ChevronDown } from 'lucide-react';
import clsx from 'clsx';
import { useRouter } from 'next/navigation';

export function ClubAdminToggle() {
  const { isClubAdminMode, setClubAdminMode, activeClubId, setActiveClubId, managedClubs, isHydrated } = useClubAdmin();
  const router = useRouter();
  const [isDropdownOpen, setIsDropdownOpen] = React.useState(false);
  const dropdownRef = React.useRef<HTMLDivElement>(null);

  React.useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (dropdownRef.current && !dropdownRef.current.contains(event.target as Node)) {
        setIsDropdownOpen(false);
      }
    };
    document.addEventListener('mousedown', handleClickOutside);
    return () => document.removeEventListener('mousedown', handleClickOutside);
  }, []);

  // Do not render anything if not hydrated or if they have no managed clubs
  if (!isHydrated || managedClubs.length === 0) {
    return null;
  }

  const activeClub = managedClubs.find(c => c.id === activeClubId);

  const handleToggle = (toAdmin: boolean) => {
    setClubAdminMode(toAdmin);
    setIsDropdownOpen(false);
    if (toAdmin) {
      router.push(`/student/manage/club`);
    } else {
      router.push(`/student/home`);
    }
  };

  const handleClubChange = (clubId: string) => {
    setActiveClubId(clubId);
    setIsDropdownOpen(false);
    if (isClubAdminMode) {
      router.push(`/student/manage/club`);
    }
  };

  return (
    <div className="flex items-center rounded-lg border border-slate-200 dark:border-white/15 bg-slate-100/90 dark:bg-white/5 p-0.5 font-mono text-[9px] md:text-[11px] uppercase tracking-wider font-bold">
      {/* Student Mode Button */}
      <button 
        type="button"
        onClick={() => handleToggle(false)}
        className={clsx(
          "px-2 md:px-2.5 py-1 rounded-md transition-all cursor-pointer",
          !isClubAdminMode 
            ? "bg-[#0057FF] text-white shadow-xs" 
            : "text-[#475467] dark:text-[#a0a4b8] hover:text-[#0A0D14] dark:hover:text-white"
        )}
      >
        <span className="hidden md:inline">STUDENT</span>
        <span className="md:hidden">STU</span>
      </button>

      {/* Club Admin Mode Button & Dropdown */}
      <div 
        ref={dropdownRef}
        className={clsx(
          "flex items-center rounded-md transition-all relative group",
          isClubAdminMode 
            ? "bg-[#0057FF] text-white shadow-xs" 
            : "text-[#475467] dark:text-[#a0a4b8] hover:text-[#0A0D14] dark:hover:text-white"
        )}
      >
        <button 
          onClick={() => {
            if (!isClubAdminMode) {
              handleToggle(true);
            } else if (managedClubs.length > 1) {
              setIsDropdownOpen(prev => !prev);
            }
          }}
          className="pl-2 md:pl-3 py-1.5 flex items-center h-full text-left"
        >
          <span className="hidden md:inline">CLUB ADMIN</span>
          <span className="md:hidden">CLUB</span>
          {isClubAdminMode && activeClub && (
            <span className="ml-1 opacity-80 hidden md:inline">· {activeClub.name}</span>
          )}
        </button>

        {isClubAdminMode && managedClubs.length > 1 && (
          <div className="relative flex items-center h-full">
            <div 
              onClick={() => setIsDropdownOpen(prev => !prev)}
              className="px-1 md:px-2 py-1.5 cursor-pointer h-full flex items-center hover:opacity-80"
            >
              <ChevronDown className={clsx("w-3 h-3 transition-transform", isDropdownOpen && "rotate-180")} />
            </div>
            
            {/* Dropdown Menu */}
            <div 
              className={clsx(
                "absolute top-full right-0 mt-1.5 w-52 bg-white dark:bg-[#111625] rounded-xl border border-slate-200 dark:border-white/10 shadow-xl overflow-hidden transition-all z-50",
                isDropdownOpen 
                  ? "opacity-100 visible" 
                  : "opacity-0 invisible group-hover:opacity-100 group-hover:visible"
              )}
            >
              {managedClubs.map(club => (
                <button
                  key={club.id}
                  onClick={() => handleClubChange(club.id)}
                  className={clsx(
                    "w-full text-left px-3.5 py-2.5 border-b border-slate-100 dark:border-white/10 last:border-b-0 text-xs font-medium normal-case tracking-normal transition-colors cursor-pointer",
                    activeClubId === club.id 
                      ? "text-white bg-[#0057FF] font-semibold" 
                      : "text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white hover:bg-slate-50 dark:hover:bg-white/10"
                  )}
                >
                  {club.name}
                </button>
              ))}
            </div>
          </div>
        )}
        
        {(!isClubAdminMode || managedClubs.length <= 1) && (
          <div className="pr-3" />
        )}
      </div>
    </div>
  );
}
