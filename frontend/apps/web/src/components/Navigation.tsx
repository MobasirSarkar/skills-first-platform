"use client";

import { identityClient } from "@/lib/connect";
import { useAuthStore } from "@/store/auth";
import { Button, ThemeToggle } from "@skills-first/ui";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { toast } from "sonner";

export function Navigation() {
  const pathname = usePathname();
  const router = useRouter();
  const accessToken = useAuthStore((s) => s.accessToken);
  const user = useAuthStore((s) => s.user);
  const clearAuth = useAuthStore((s) => s.clearAuth);

  const handleLogout = async () => {
    try {
      await identityClient.logout({});
    } catch {
      // Best-effort; clear local state regardless.
    }
    clearAuth();
    toast.success("Logged out");
    router.replace("/login");
  };

  const navLinks = [
    { href: "/dashboard", label: "Dashboard", role: "USER_ROLE_CANDIDATE" },
    { href: "/assessments", label: "Assessments", role: "USER_ROLE_CANDIDATE" },
    { href: "/submissions", label: "Submissions", role: "USER_ROLE_CANDIDATE" },
    { href: "/profile", label: "My Profile", role: "USER_ROLE_CANDIDATE" },
    { href: "/recruiter/company", label: "Recruiter Portal", role: "USER_ROLE_RECRUITER" },
  ];

  return (
    <nav className="border-b border-border bg-background px-6 py-4 flex items-center justify-between">
      <div className="flex items-center gap-8">
        <Link href="/" className="font-display text-xl font-bold tracking-tight text-primary">
          Skills-First
        </Link>
        {accessToken && (
          <div className="flex items-center gap-4">
            {navLinks
              .filter((link) => !link.role || link.role === user?.role)
              .map((link) => {
                const active = pathname === link.href;
                return (
                  <Link
                    key={link.href}
                    href={link.href}
                    className={`text-sm font-medium transition-colors hover:text-foreground ${
                      active
                        ? "text-foreground border-b-2 border-primary pb-1"
                        : "text-muted-foreground"
                    }`}
                  >
                    {link.label}
                  </Link>
                );
              })}
          </div>
        )}
      </div>

      <div className="flex items-center gap-3">
        <ThemeToggle />
        {accessToken ? (
          <Button
            variant="outline"
            size="sm"
            onClick={handleLogout}
            className="border-border text-muted-foreground hover:bg-accent hover:text-foreground"
          >
            Logout
          </Button>
        ) : (
          pathname !== "/login" &&
          pathname !== "/register" && (
            <Button
              size="sm"
              className="bg-primary hover:bg-primary/90 text-primary-foreground"
              asChild
            >
              <Link href="/login">Login</Link>
            </Button>
          )
        )}
      </div>
    </nav>
  );
}
