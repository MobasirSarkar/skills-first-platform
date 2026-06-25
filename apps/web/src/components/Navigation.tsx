"use client";

import { ThemeToggle } from "@skills-first/ui";
import { Button } from "@skills-first/ui";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";

export function Navigation() {
  const pathname = usePathname();
  const router = useRouter();
  const [isLoggedIn, setIsLoggedIn] = useState(false);
  const [role, setRole] = useState<string | null>(null);

  // biome-ignore lint/correctness/useExhaustiveDependencies: pathname is used to re-run the effect on route changes
  useEffect(() => {
    const token = localStorage.getItem("token");
    const storedRole = localStorage.getItem("role");
    setIsLoggedIn(!!token);
    setRole(storedRole);
  }, [pathname]);

  const handleLogout = () => {
    localStorage.removeItem("token");
    localStorage.removeItem("role");
    localStorage.removeItem("userId");
    setIsLoggedIn(false);
    setRole(null);
    router.push("/login");
  };

  const navLinks = [
    { href: "/dashboard", label: "Dashboard", role: "USER_ROLE_CANDIDATE" },
    { href: "/assessments", label: "Assessments", role: "USER_ROLE_CANDIDATE" },
    { href: "/submissions", label: "Submissions", role: "USER_ROLE_CANDIDATE" },
    { href: "/profile", label: "My Profile", role: "USER_ROLE_CANDIDATE" },
    { href: "/recruiter/company", label: "Recruiter Portal", role: "USER_ROLE_RECRUITER" },
  ];

  return (
    <nav className="border-b bg-card px-6 py-4 flex items-center justify-between shadow-sm">
      <div className="flex items-center gap-8">
        <Link href="/" className="font-display text-xl font-bold tracking-tight text-primary">
          Antigravity Skills
        </Link>
        {isLoggedIn && (
          <div className="flex items-center gap-4">
            {navLinks
              .filter((link) => !link.role || link.role === role)
              .map((link) => {
                const active = pathname === link.href;
                return (
                  <Link
                    key={link.href}
                    href={link.href}
                    className={`text-sm font-medium transition-colors hover:text-primary ${
                      active
                        ? "text-primary border-b-2 border-primary pb-1"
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

      <div className="flex items-center gap-4">
        <ThemeToggle />
        {isLoggedIn ? (
          <Button variant="outline" size="sm" onClick={handleLogout}>
            Logout
          </Button>
        ) : (
          pathname !== "/login" &&
          pathname !== "/register" && (
            <Button size="sm" asChild>
              <Link href="/login">Login</Link>
            </Button>
          )
        )}
      </div>
    </nav>
  );
}
