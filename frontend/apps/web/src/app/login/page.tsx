"use client";

import { Navigation } from "@/components/Navigation";
import { identityClient } from "@/lib/connect";
import { useAuthStore } from "@/store/auth";
import { ConnectError } from "@connectrpc/connect";
import { zodResolver } from "@hookform/resolvers/zod";
import { UserRole } from "@skills-first/api";
import {
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  Input,
  Label,
} from "@skills-first/ui";
import { useMutation } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useEffect } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import * as zod from "zod";

const loginSchema = zod.object({
  email: zod.string().email("Invalid email address"),
  password: zod.string().min(1, "Password is required"),
});

type LoginFormValues = zod.infer<typeof loginSchema>;

function LoginContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const recruiterQuery = searchParams.get("recruiter") === "true";
  const setAuth = useAuthStore((s) => s.setAuth);
  const accessToken = useAuthStore((s) => s.accessToken);
  const isHydrated = useAuthStore((s) => s.isHydrated);
  const authUser = useAuthStore((s) => s.user);

  useEffect(() => {
    if (!isHydrated || !accessToken) return;
    router.replace(authUser?.role === "USER_ROLE_RECRUITER" ? "/recruiter/company" : "/dashboard");
  }, [isHydrated, accessToken, authUser, router]);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: "", password: "" },
  });

  const loginMutation = useMutation({
    mutationFn: (values: LoginFormValues) =>
      identityClient.login({ email: values.email, password: values.password }),
    onSuccess: (data) => {
      const token = data.tokens?.accessToken;
      const user = data.user;
      if (token && user) {
        const isRecruiter = user.role === UserRole.RECRUITER;
        const role = isRecruiter ? "USER_ROLE_RECRUITER" : "USER_ROLE_CANDIDATE";
        setAuth(token, { id: user.id, role });
        toast.success("Welcome back!");
        router.push(role === "USER_ROLE_CANDIDATE" ? "/dashboard" : "/recruiter/company");
      }
    },
    onError: (err: unknown) => {
      const msg =
        err instanceof ConnectError ? err.rawMessage : (err as { message?: string })?.message;
      toast.error(msg || "Login failed. Please verify your credentials.");
    },
  });

  const onSubmit = (values: LoginFormValues) => loginMutation.mutate(values);

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col">
      <Navigation />
      <div className="flex-1 flex items-center justify-center p-6 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-indigo-600/5 blur-[120px]" />
        <div className="absolute bottom-[-10%] right-[-10%] h-[500px] w-[500px] rounded-full bg-emerald-600/5 blur-[120px]" />

        <Card className="max-w-md w-full border border-border bg-card/60 backdrop-blur-xl p-6">
          <CardHeader className="space-y-1">
            <CardTitle className="text-2xl font-bold font-display text-foreground text-center">
              Welcome Back
            </CardTitle>
            <CardDescription className="text-muted-foreground text-center">
              Enter your credentials to access your account
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
              <div className="space-y-2">
                <Label htmlFor="email" className="text-foreground">
                  Email Address
                </Label>
                <Input
                  id="email"
                  type="email"
                  placeholder="john@example.com"
                  className="bg-background border-border text-foreground placeholder:text-muted-foreground focus:border-primary"
                  {...register("email")}
                />
                {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
              </div>

              <div className="space-y-2">
                <Label htmlFor="password" className="text-foreground">
                  Password
                </Label>
                <Input
                  id="password"
                  type="password"
                  placeholder="â€¢â€¢â€¢â€¢â€¢â€¢â€¢â€¢"
                  className="bg-background border-border text-foreground placeholder:text-muted-foreground focus:border-primary"
                  {...register("password")}
                />
                {errors.password && (
                  <p className="text-xs text-destructive">{errors.password.message}</p>
                )}
              </div>

              <Button
                type="submit"
                isLoading={loginMutation.isPending}
                className={`w-full font-semibold ${
                  recruiterQuery
                    ? "bg-emerald-600 hover:bg-emerald-500 text-white"
                    : "bg-primary hover:bg-primary/90 text-primary-foreground"
                }`}
                data-testid="login-submit"
              >
                {loginMutation.isPending ? "Signing In..." : "Sign In"}
              </Button>
            </form>

            <div className="text-center text-sm text-muted-foreground">
              Don't have an account?{" "}
              <Link
                href={`/register${recruiterQuery ? "?role=recruiter" : ""}`}
                className="text-primary hover:underline"
              >
                Create Account
              </Link>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

export default function LoginPage() {
  return (
    <Suspense
      fallback={
        <div className="min-h-screen bg-background text-foreground flex items-center justify-center">
          Loading login...
        </div>
      }
    >
      <LoginContent />
    </Suspense>
  );
}
