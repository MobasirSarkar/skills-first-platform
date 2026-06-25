"use client";

import { Navigation } from "@/components/Navigation";
import { identityClient } from "@/lib/connect";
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
import { Suspense, useState } from "react";
import { useForm } from "react-hook-form";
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
  const [error, setError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: {
      email: "",
      password: "",
    },
  });

  const loginMutation = useMutation({
    mutationFn: async (values: LoginFormValues) => {
      setError(null);
      const resp = await identityClient.login({
        email: values.email,
        password: values.password,
      });
      return resp;
    },
    onSuccess: (data) => {
      if (data.tokens) {
        localStorage.setItem("token", data.tokens.accessToken);
        if (data.user) {
          localStorage.setItem("userId", data.user.id);
          // Check role: UserRole enum USER_ROLE_CANDIDATE is 1, USER_ROLE_RECRUITER is 2.
          const isRecruiter = data.user.role === UserRole.RECRUITER;
          const roleStr = isRecruiter ? "USER_ROLE_RECRUITER" : "USER_ROLE_CANDIDATE";
          localStorage.setItem("role", roleStr);

          if (roleStr === "USER_ROLE_CANDIDATE") {
            router.push("/dashboard");
          } else {
            router.push("/recruiter/company");
          }
        }
      }
    },
    onError: (err: unknown) => {
      const errorObj = err as { message?: string } | null;
      setError(errorObj?.message || "Login failed. Please verify your credentials.");
    },
  });

  const onSubmit = (values: LoginFormValues) => {
    loginMutation.mutate(values);
  };

  return (
    <div className="min-h-screen bg-[#030712] text-white flex flex-col">
      <Navigation />
      <div className="flex-1 flex items-center justify-center p-6 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-indigo-600/5 blur-[120px]" />
        <div className="absolute bottom-[-10%] right-[-10%] h-[500px] w-[500px] rounded-full bg-emerald-600/5 blur-[120px]" />

        <Card className="max-w-md w-full border border-white/5 bg-black/40 backdrop-blur-xl p-6">
          <CardHeader className="space-y-1">
            <CardTitle className="text-2xl font-bold font-display text-white text-center">
              Welcome Back
            </CardTitle>
            <CardDescription className="text-gray-400 text-center">
              Enter your credentials to access your account
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            {error && (
              <div className="bg-destructive/15 border border-destructive/20 text-destructive text-sm p-3 rounded-md">
                {error}
              </div>
            )}

            <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
              <div className="space-y-2">
                <Label htmlFor="email" className="text-gray-300">
                  Email Address
                </Label>
                <Input
                  id="email"
                  type="email"
                  placeholder="john@example.com"
                  className="bg-black/50 border-white/10 text-white placeholder-gray-500 focus:border-indigo-500"
                  {...register("email")}
                />
                {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
              </div>

              <div className="space-y-2">
                <Label htmlFor="password" className="text-gray-300">
                  Password
                </Label>
                <Input
                  id="password"
                  type="password"
                  placeholder="••••••••"
                  className="bg-black/50 border-white/10 text-white placeholder-gray-500 focus:border-indigo-500"
                  {...register("password")}
                />
                {errors.password && (
                  <p className="text-xs text-destructive">{errors.password.message}</p>
                )}
              </div>

              <Button
                type="submit"
                disabled={loginMutation.isPending}
                className={`w-full text-white font-semibold ${
                  recruiterQuery
                    ? "bg-emerald-600 hover:bg-emerald-500"
                    : "bg-indigo-600 hover:bg-indigo-500"
                }`}
                data-testid="login-submit"
              >
                {loginMutation.isPending ? "Signing In..." : "Sign In"}
              </Button>
            </form>

            <div className="text-center text-sm text-gray-400">
              Don't have an account?{" "}
              <Link
                href={`/register${recruiterQuery ? "?role=recruiter" : ""}`}
                className="text-indigo-400 hover:underline"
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
        <div className="min-h-screen bg-[#030712] text-white flex items-center justify-center">
          Loading login...
        </div>
      }
    >
      <LoginContent />
    </Suspense>
  );
}
