"use client";

import { Navigation } from "@/components/Navigation";
import { identityClient } from "@/lib/connect";
import { zodResolver } from "@hookform/resolvers/zod";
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

const registerSchema = zod.object({
  fullName: zod.string().min(2, "Name must be at least 2 characters"),
  email: zod.string().email("Invalid email address"),
  password: zod.string().min(8, "Password must be at least 8 characters"),
  role: zod.enum(["candidate", "recruiter"]),
});

type RegisterFormValues = zod.infer<typeof registerSchema>;

function RegisterContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const defaultRole = searchParams.get("role") === "recruiter" ? "recruiter" : "candidate";
  const [error, setError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    formState: { errors },
  } = useForm<RegisterFormValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      fullName: "",
      email: "",
      password: "",
      role: defaultRole,
    },
  });

  const selectedRole = watch("role");

  const registerMutation = useMutation({
    mutationFn: async (values: RegisterFormValues) => {
      setError(null);
      if (values.role === "candidate") {
        const resp = await identityClient.registerCandidate({
          email: values.email,
          password: values.password,
          fullName: values.fullName,
        });
        return { user: resp.user, tokens: resp.tokens, role: "USER_ROLE_CANDIDATE" };
      }
      const resp = await identityClient.registerRecruiter({
        email: values.email,
        password: values.password,
        fullName: values.fullName,
      });
      return { user: resp.user, tokens: resp.tokens, role: "USER_ROLE_RECRUITER" };
    },
    onSuccess: (data) => {
      if (data.tokens) {
        localStorage.setItem("token", data.tokens.accessToken);
        localStorage.setItem("role", data.role);
        if (data.user) {
          localStorage.setItem("userId", data.user.id);
        }
        if (data.role === "USER_ROLE_CANDIDATE") {
          router.push("/dashboard");
        } else {
          router.push("/recruiter/company");
        }
      }
    },
    onError: (err: unknown) => {
      const errorObj = err as { message?: string } | null;
      setError(errorObj?.message || "Registration failed. Please try again.");
    },
  });

  const onSubmit = (values: RegisterFormValues) => {
    registerMutation.mutate(values);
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
              Create an Account
            </CardTitle>
            <CardDescription className="text-gray-400 text-center">
              Enter your details to register on the skills-first platform
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            {error && (
              <div className="bg-destructive/15 border border-destructive/20 text-destructive text-sm p-3 rounded-md">
                {error}
              </div>
            )}

            <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
              {/* Role selection tab button style */}
              <div className="grid grid-cols-2 gap-2 p-1 bg-white/5 border border-white/10 rounded-lg">
                <button
                  type="button"
                  onClick={() => setValue("role", "candidate")}
                  className={`py-2 text-sm font-semibold rounded-md transition-all ${
                    selectedRole === "candidate"
                      ? "bg-indigo-600 text-white"
                      : "text-gray-400 hover:text-white"
                  }`}
                >
                  Candidate
                </button>
                <button
                  type="button"
                  onClick={() => setValue("role", "recruiter")}
                  className={`py-2 text-sm font-semibold rounded-md transition-all ${
                    selectedRole === "recruiter"
                      ? "bg-emerald-600 text-white"
                      : "text-gray-400 hover:text-white"
                  }`}
                >
                  Recruiter
                </button>
              </div>

              <div className="space-y-2">
                <Label htmlFor="fullName" className="text-gray-300">
                  Full Name
                </Label>
                <Input
                  id="fullName"
                  placeholder="John Doe"
                  className="bg-black/50 border-white/10 text-white placeholder-gray-500 focus:border-indigo-500"
                  {...register("fullName")}
                />
                {errors.fullName && (
                  <p className="text-xs text-destructive">{errors.fullName.message}</p>
                )}
              </div>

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
                disabled={registerMutation.isPending}
                className={`w-full text-white font-semibold ${
                  selectedRole === "candidate"
                    ? "bg-indigo-600 hover:bg-indigo-500"
                    : "bg-emerald-600 hover:bg-emerald-500"
                }`}
                data-testid="register-submit"
              >
                {registerMutation.isPending ? "Registering..." : "Register"}
              </Button>
            </form>

            <div className="text-center text-sm text-gray-400">
              Already have an account?{" "}
              <Link href="/login" className="text-indigo-400 hover:underline">
                Sign In
              </Link>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

export default function RegisterPage() {
  return (
    <Suspense
      fallback={
        <div className="min-h-screen bg-[#030712] text-white flex items-center justify-center">
          Loading registration...
        </div>
      }
    >
      <RegisterContent />
    </Suspense>
  );
}
