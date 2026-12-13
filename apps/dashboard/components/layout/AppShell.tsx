'use client';
/* eslint-disable react-hooks/set-state-in-effect, @typescript-eslint/no-explicit-any */

import React, { useEffect, useState } from 'react';
import { Layout, Menu, Avatar, Space, Dropdown, Typography, theme as antdTheme } from 'antd';
import { 
  DashboardOutlined, 
  CalendarOutlined, 
  TeamOutlined, 
  BellOutlined, 
  UserOutlined,
  LogoutOutlined,
  CheckSquareOutlined,
  MonitorOutlined,
  FileTextOutlined,
  BgColorsOutlined,
  LaptopOutlined,
  SunOutlined,
  MoonOutlined,
  BookOutlined,
  BlockOutlined,
  InfoCircleOutlined,
  BarChartOutlined,
  ControlOutlined,
  FileProtectOutlined,
  SlidersOutlined,
  SecurityScanOutlined,
} from '@ant-design/icons';
import { useRouter, usePathname } from 'next/navigation';
import { useTheme } from 'next-themes';
import { useCurrentUser } from '../../hooks/useCurrentUser';
import { useLogout } from '../../hooks/useLogout';
import { canViewStudentDirectory, canViewAcademicCatalog } from '../../lib/auth-helpers';
import { NotificationPopover } from '../notifications/NotificationPopover';
import { useRealtimeNotifications } from '../../hooks/useRealtimeNotifications';
import { NstLogoMark } from '../brand/NstLogo';
import { DevClubBadge } from '../brand/DevClubBadge';
import { DevClubCreditsModal } from '../brand/DevClubCreditsModal';
import { DASHBOARD_APP_VERSION } from '../../lib/brand-config';

const { Header, Sider, Content } = Layout;
const { Text } = Typography;
const { useToken } = antdTheme;

function getPageTitle(pathname: string): string {
  const routeTitles: Record<string, string> = {
    '/admin': 'Platform Administration',
    '/admin/privacy-policy': 'Privacy Policy',
    '/dashboard': 'Dashboard',
    '/events': 'Events',
    '/clubs': 'Clubs',
    '/notifications': 'Notifications',
    '/profile': 'Profile',
    '/admin/approvals': 'Approvals',
    '/admin/users': 'Users & Roles',
    '/admin/academic-programs': 'Academic Programs',
    '/admin/academic-batches': 'Academic Batches',
    '/admin/audit-logs': 'Audit Logs',
    '/admin/queues': 'Queues',
    '/admin/analytics': 'Analytics',
    '/admin/rate-limits': 'Rate Limits',
    '/admin/traffic-security': 'Traffic & Security',
  };

  // Exact match
  if (routeTitles[pathname]) return routeTitles[pathname];

  // Dynamic route patterns
  if (/^\/events\/[^/]+\/registrations$/.test(pathname)) return 'Registrations';
  if (/^\/events\/[^/]+\/teams$/.test(pathname)) return 'Teams';
  if (/^\/events\/[^/]+\/attendance$/.test(pathname)) return 'Attendance';
  if (/^\/events\/[^/]+\/edit$/.test(pathname)) return 'Edit Event';
  if (/^\/events\/[^/]+\/register$/.test(pathname)) return 'Register';
  if (/^\/events\/[^/]+$/.test(pathname)) return 'Event Detail';
  if (/^\/clubs\/[^/]+$/.test(pathname)) return '';
  if (/^\/admin\/users\/[^/]+$/.test(pathname)) return 'User Detail';
  if (/^\/admin\/analytics\/[^/]+$/.test(pathname)) return 'Analytics';

  // Fallback: capitalize first segment
  const segment = pathname.split('/').filter(Boolean)[0];
  return segment ? segment.charAt(0).toUpperCase() + segment.slice(1) : 'Dashboard';
}

function formatRoleDisplay(role?: string | null): string {
  if (!role) return '';
  const roleMap: Record<string, string> = {
    'PLATFORM_ADMIN': 'Platform Admin',
    'FACULTY_ADMIN': 'Faculty Admin',
    'FACULTY_MENTOR': 'Faculty Mentor',
    'CLUB_ADMIN': 'Club Admin',
    'CORE_MEMBER': 'Core Member',
    'STUDENT': 'Student',
  };
  return roleMap[role] || role.replace(/_/g, ' ');
}

export function AppShell({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const { theme, setTheme, resolvedTheme } = useTheme();
  const { token } = useToken();
  const [mounted, setMounted] = useState(false);
  const [isCreditsOpen, setIsCreditsOpen] = useState(false);
  const { data: currentUser } = useCurrentUser();

  // Initialize global real-time notifications
  useRealtimeNotifications();

  useEffect(() => {
    setMounted(true);
  }, []);

  const isDark = mounted && (resolvedTheme === 'dark' || (!resolvedTheme && theme === 'dark'));

  const isPlatformAdmin = currentUser?.global_role === 'PLATFORM_ADMIN';
  const isFacultyAdmin = currentUser?.global_role === 'FACULTY_ADMIN';
  const isFacultyMentor = currentUser?.global_role === 'FACULTY_MENTOR' || (currentUser?.club_memberships?.some((m: any) => m.role === 'FACULTY_MENTOR') ?? false);
  const isAdmin = isPlatformAdmin || isFacultyAdmin;
  const canApprove = isAdmin || isFacultyMentor;

  const { mutate: logout } = useLogout();

  const handleLogout = () => {
    logout();
  };

  // OVERVIEW GROUP
  const overviewChildren = [
    { key: '/dashboard', icon: <DashboardOutlined />, label: 'Dashboard' },
    { key: '/events', icon: <CalendarOutlined />, label: 'Events' },
    { key: '/clubs', icon: <TeamOutlined />, label: 'Clubs' },
  ];

  const menuItems: any[] = [
    {
      type: 'group',
      label: <span style={{ color: token.colorTextSecondary, fontWeight: 600, fontSize: 11, letterSpacing: '0.05em' }}>OPERATIONS</span>,
      children: overviewChildren,
    }
  ];

  // ADMINISTRATION GROUP
  if (isAdmin || canApprove) {
    const adminChildren: { key: string; icon: React.ReactNode; label: string }[] = [];
    
    if (isPlatformAdmin) {
      adminChildren.push({ key: '/admin', icon: <ControlOutlined />, label: 'Admin Hub' });
    }

    if (isAdmin) {
      adminChildren.push({ key: '/admin/analytics', icon: <BarChartOutlined />, label: 'Analytics' });
    }

    if (canApprove) {
      adminChildren.push({ key: '/admin/approvals', icon: <CheckSquareOutlined />, label: 'Approvals' });
    }
    
    if (canViewStudentDirectory(currentUser)) {
      adminChildren.push({ key: '/admin/users', icon: <UserOutlined />, label: 'Users & Roles' });
    }
    
    if (canViewAcademicCatalog(currentUser)) {
      adminChildren.push({ key: '/admin/academic-programs', icon: <BookOutlined />, label: 'Academic Programs' });
      adminChildren.push({ key: '/admin/academic-batches', icon: <BlockOutlined />, label: 'Academic Batches' });
    }

    if (isPlatformAdmin) {
      adminChildren.push({ key: '/admin/rate-limits', icon: <SlidersOutlined />, label: 'Rate Limits' });
      adminChildren.push({ key: '/admin/traffic-security', icon: <SecurityScanOutlined />, label: 'Traffic & Security' });
      adminChildren.push({ key: '/admin/privacy-policy', icon: <FileProtectOutlined />, label: 'Privacy Policy' });
      adminChildren.push({ key: '/admin/audit-logs', icon: <FileTextOutlined />, label: 'Audit Logs' });
      adminChildren.push({ key: '/admin/queues', icon: <MonitorOutlined />, label: 'Queues' });
    }

    if (adminChildren.length > 0) {
      menuItems.push({
        type: 'group',
        label: <span style={{ color: token.colorTextSecondary, fontWeight: 600, fontSize: 11, letterSpacing: '0.05em', marginTop: 12, display: 'block' }}>ADMINISTRATION</span>,
        children: adminChildren,
      });
    }
  }

  // Determine active keys
  let selectedKeys = [pathname];
  if (pathname === '/admin') selectedKeys = ['/admin'];
  if (pathname.startsWith('/admin/privacy-policy')) selectedKeys = ['/admin/privacy-policy'];
  if (pathname.startsWith('/events/')) selectedKeys = ['/events'];
  if (pathname.startsWith('/clubs/')) selectedKeys = ['/clubs'];
  if (pathname.startsWith('/admin/users/')) selectedKeys = ['/admin/users'];
  if (pathname.startsWith('/admin/academic-programs/')) selectedKeys = ['/admin/academic-programs'];
  if (pathname.startsWith('/admin/academic-batches/')) selectedKeys = ['/admin/academic-batches'];
  if (pathname.startsWith('/admin/audit-logs/')) selectedKeys = ['/admin/audit-logs'];
  if (pathname.startsWith('/admin/queues/')) selectedKeys = ['/admin/queues'];
  if (pathname.startsWith('/admin/analytics/')) selectedKeys = ['/admin/analytics'];
  if (pathname.startsWith('/admin/rate-limits')) selectedKeys = ['/admin/rate-limits'];
  if (pathname.startsWith('/admin/traffic-security')) selectedKeys = ['/admin/traffic-security'];

  const themeMenu = mounted ? [
    {
      key: 'theme-group',
      label: 'Theme',
      type: 'group',
      children: [
        {
          key: 'theme-light',
          icon: <SunOutlined />,
          label: 'Light',
          onClick: () => setTheme('light'),
          style: { fontWeight: theme === 'light' ? 'bold' : 'normal' }
        },
        {
          key: 'theme-dark',
          icon: <MoonOutlined />,
          label: 'Dark',
          onClick: () => setTheme('dark'),
          style: { fontWeight: theme === 'dark' ? 'bold' : 'normal' }
        },
        {
          key: 'theme-system',
          icon: <LaptopOutlined />,
          label: 'System',
          onClick: () => setTheme('system'),
          style: { fontWeight: theme === 'system' ? 'bold' : 'normal' }
        }
      ]
    },
    { type: 'divider' }
  ] : [];

  return (
    <Layout style={{ height: '100vh', overflow: 'hidden' }}>
      <Sider 
        breakpoint="lg" 
        collapsedWidth="0"
        theme={isDark ? 'dark' : 'light'}
        width={220}
        style={{ 
          borderRight: `1px solid ${token.colorBorderSecondary}`, 
          height: '100vh', 
          display: 'flex', 
          flexDirection: 'column',
          backgroundColor: token.colorBgContainer
        }}
      >
        <div style={{ 
          height: 60, 
          display: 'flex', 
          alignItems: 'center', 
          gap: 10, 
          padding: '0 16px', 
          borderBottom: `1px solid ${token.colorBorderSecondary}`, 
          flexShrink: 0,
          backgroundColor: token.colorBgContainer
        }}>
          <div style={{ width: 32, height: 32, borderRadius: 10, background: 'linear-gradient(135deg, #2563EB, #0047FF)', display: 'flex', alignItems: 'center', justifyContent: 'center', boxShadow: '0 4px 12px rgba(0, 87, 255, 0.35)', flexShrink: 0 }}>
            <NstLogoMark size={16} color="#FFFFFF" />
          </div>
          <div style={{ display: 'flex', flexDirection: 'column', lineHeight: 1, userSelect: 'none' }}>
            <div style={{ display: 'flex', alignItems: 'baseline', gap: 4 }}>
              <span style={{ color: token.colorText, fontWeight: 800, fontSize: 15, letterSpacing: '-0.02em', fontFamily: 'var(--font-sans), Inter, sans-serif' }}>NST</span>
              <span style={{ color: isDark ? '#7AA2FF' : '#0057FF', fontWeight: 800, fontSize: 15, letterSpacing: '-0.02em', fontFamily: 'var(--font-sans), Inter, sans-serif' }}>EVENTS</span>
            </div>
            <span style={{ fontSize: 9, fontWeight: 600, letterSpacing: '0.1em', textTransform: 'uppercase', color: token.colorTextSecondary, marginTop: 3, fontFamily: 'var(--font-mono), monospace' }}>
              STUDENT DEVELOPER CLUB
            </span>
          </div>
        </div>
        <div style={{ flex: 1, overflowY: 'auto' }}>
          <Menu 
            theme={isDark ? 'dark' : 'light'} 
            mode="inline" 
            selectedKeys={selectedKeys}
            onClick={({ key }) => router.push(key)}
            items={menuItems}
            style={{ padding: '8px 4px', borderRight: 0, background: 'transparent' }}
          />
        </div>
        <div style={{ 
          padding: '12px 14px', 
          borderTop: `1px solid ${token.colorBorderSecondary}`, 
          flexShrink: 0, 
          backgroundColor: isDark ? 'rgba(12, 13, 18, 0.7)' : 'rgba(248, 249, 250, 0.95)' 
        }}>
          <DevClubBadge
            variant={isDark ? "terminal" : "compact"}
            size="sm"
            onClick={() => setIsCreditsOpen(true)}
            className="w-full justify-center"
          />
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 6, fontSize: 10, color: token.colorTextSecondary, fontFamily: 'monospace' }}>
            <span>v{DASHBOARD_APP_VERSION}</span>
            <button 
              type="button" 
              onClick={() => setIsCreditsOpen(true)}
              style={{ color: token.colorTextSecondary, background: 'none', border: 'none', cursor: 'pointer', padding: 0 }}
              className="hover:text-[#0057FF]"
            >
              Credits
            </button>
          </div>
        </div>
      </Sider>
      <Layout>
        <Header style={{ 
          height: 48, 
          padding: '0 16px', 
          display: 'flex', 
          justifyContent: 'space-between', 
          alignItems: 'center', 
          borderBottom: `1px solid ${token.colorBorderSecondary}`, 
          lineHeight: '48px',
          background: token.colorBgContainer
        }}>
          <div style={{ color: token.colorText, fontWeight: 500, fontSize: 14 }}>
            {getPageTitle(pathname)}
          </div>
          <Space size="middle">
            <NotificationPopover />
            <Dropdown
              menu={{
                items: [
                  ...themeMenu,
                  ...(isAdmin ? [
                    {
                      key: 'admin-hub',
                      icon: <ControlOutlined />,
                      label: 'Platform Admin',
                      onClick: () => router.push('/admin'),
                    },
                  ] : []),
                  {
                    key: 'student-portal',
                    icon: <UserOutlined />,
                    label: 'Student Portal',
                    onClick: () => router.push('/student/home'),
                  },
                  {
                    key: 'about-dev-club',
                    icon: <InfoCircleOutlined />,
                    label: 'NST Student Developer Club',
                    onClick: () => setIsCreditsOpen(true),
                  },
                  {
                    key: 'logout',
                    icon: <LogoutOutlined />,
                    label: 'Sign Out',
                    danger: true,
                    onClick: handleLogout,
                  },
                ] as any,
              }}
              trigger={['click']}
            >
              <div 
                style={{ 
                  cursor: 'pointer', 
                  display: 'flex', 
                  alignItems: 'center', 
                  gap: 8, 
                  padding: '2px 8px', 
                  borderRadius: 4, 
                  transition: 'background 0.2s',
                  backgroundColor: 'transparent'
                }}
              >
                <div className="hidden sm:flex" style={{ flexDirection: 'column', lineHeight: 1.1, textAlign: 'right' }}>
                  <Text strong style={{ fontSize: 12, color: token.colorText }}>
                    {currentUser?.full_name || currentUser?.email}
                  </Text>
                  <Text type="secondary" style={{ fontSize: 11 }}>
                    {formatRoleDisplay(currentUser?.global_role)}
                  </Text>
                </div>
                <Avatar size="small" icon={<UserOutlined />} src={currentUser?.avatar_url} style={{ backgroundColor: token.colorPrimary, marginLeft: 4 }} />
              </div>
            </Dropdown>
          </Space>
        </Header>
        <Content id="main-content" style={{ padding: '16px', overflow: 'auto' }}>
          {children}
        </Content>
      </Layout>
      <DevClubCreditsModal
        isOpen={isCreditsOpen}
        onClose={() => setIsCreditsOpen(false)}
      />
    </Layout>
  );
}
