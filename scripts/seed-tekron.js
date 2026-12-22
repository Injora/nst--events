// Seeds local Tekron 3.0 events and the dev admin. Safe to re-run: rows are matched by slug and id.
// Usage: ADMIN_DATABASE_URL=postgresql://postgres:postgres@localhost:5440/<db> node scripts/seed-tekron.js
const { PrismaClient } = require('@prisma/client');
const { validateDatabaseUrl } = require('./ensure-dev-roles');

const DEV_ADMIN_ID = '7e4a0000-0000-4000-8000-000000000001';

// Fest days are relative to the first seed so the schedule is always upcoming.
const at = (day, hour) => {
  const d = new Date();
  d.setDate(d.getDate() + 30 + day);
  d.setHours(hour, 0, 0, 0);
  return d;
};

const events = [
  {
    slug: 'chrono-hack',
    title: 'Chrono Hack',
    description: 'A 24-hour hackathon. Pick an era, find a problem people had then, and build the fix with what we have now.',
    venue: 'Innovation Lab, Block B, ADYPU Lohegaon',
    startTime: at(0, 10),
    endTime: at(1, 10),
    unstopUrl: 'https://unstop.com/hackathons',
    submissionInstructions: 'Submit your repository link and a 3-minute demo video on Unstop before the 24 hours end. One submission per team.',
  },
  {
    slug: 'paradox-ctf',
    title: 'Paradox CTF',
    description: 'Capture the flag across web, crypto, forensics and reversing. Teams of up to three.',
    venue: 'Computer Centre, Lab 4, ADYPU Lohegaon',
    startTime: at(1, 11),
    endTime: at(1, 17),
    unstopUrl: 'https://unstop.com/competitions',
    submissionInstructions: 'Enter flags on the scoreboard during the event. The top five teams send a write-up by midnight.',
  },
  {
    slug: 'relic-robotics',
    title: 'Relic Robotics',
    description: 'Drive a robot you built through a ruined temple and bring back the relic. Fastest clean run wins.',
    venue: 'Main Arena, Sports Complex, ADYPU Lohegaon',
    startTime: at(1, 14),
    endTime: at(1, 19),
    unstopUrl: 'https://unstop.com/competitions',
  },
  {
    slug: 'futures-forum',
    title: 'Futures Forum',
    description: 'An open evening of short talks on where the next decade of technology goes, followed by questions.',
    venue: 'Auditorium, Block A, ADYPU Lohegaon',
    startTime: at(2, 16),
    endTime: at(2, 19),
  },
];

async function main() {
  const url = process.env.ADMIN_DATABASE_URL;
  validateDatabaseUrl(url);
  const prisma = new PrismaClient({ datasources: { db: { url } } });
  try {
    for (const event of events) {
      await prisma.tekronEvent.upsert({
        where: { slug: event.slug },
        update: {},
        create: { ...event, status: 'published' },
      });
    }
    await prisma.user.upsert({
      where: { id: DEV_ADMIN_ID },
      update: {},
      create: {
        id: DEV_ADMIN_ID,
        email: 'tekron-admin@nst.test',
        fullName: 'Tekron Dev Admin',
        googleSub: 'local-dev-only-tekron-admin',
        globalRole: 'PLATFORM_ADMIN',
      },
    });
    console.log(`Seeded ${events.length} Tekron events and the dev admin.`);
    console.log(`For local admin sign-in, start the API with TEKRON_DEV_ADMIN_ID=${DEV_ADMIN_ID}`);
  } finally {
    await prisma.$disconnect();
  }
}

main().catch((err) => {
  console.error(`[seed-tekron] ${String(err.message).replace(/:\/\/[^@\s]+@/g, '://***@')}`);
  process.exit(1);
});
