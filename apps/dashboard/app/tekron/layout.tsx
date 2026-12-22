import type { Metadata } from 'next';
import type { ReactNode } from 'react';
import { Big_Shoulders, Instrument_Sans, Michroma, Space_Grotesk } from 'next/font/google';
import { TekronHeader } from '../../components/tekron/TekronHeader';
import './tekron.css';

const display = Big_Shoulders({ variable: '--tk-font-display', subsets: ['latin'] });
const body = Instrument_Sans({ variable: '--tk-font-body', subsets: ['latin'] });
const wordmark = Michroma({ variable: '--tk-font-wordmark', subsets: ['latin'], weight: '400' });
const tagline = Space_Grotesk({ variable: '--tk-font-tagline', subsets: ['latin'] });

export const metadata: Metadata = {
  title: { absolute: 'Tekron 3.0 — A Journey Through Time' },
  description: 'Events, venues, schedules and submissions for Tekron 3.0, open to students from every college.',
};

export default function TekronLayout({ children }: { children: ReactNode }) {
  return (
    <div className={`tekron ${display.variable} ${body.variable} ${wordmark.variable} ${tagline.variable}`}>
      <TekronHeader />
      <main className="tk-main">{children}</main>
    </div>
  );
}
