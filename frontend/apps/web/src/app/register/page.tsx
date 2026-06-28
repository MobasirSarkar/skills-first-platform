"use client";

import { Navigation } from "@/components/Navigation";
import { identityClient } from "@/lib/connect";
import { useAuthStore } from "@/store/auth";
import { ConnectError } from "@connectrpc/connect";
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
import { Suspense } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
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
  const setAuth = useAuthStore((s) => s.setAuth);

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    formState: { errors },
  } = useForm<RegisterFormValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: { fullName: "", email: "", password: "", role: defaultRole },
  });

  const selectedRole = watch("role");

  const registerMutation = useMutation({
    mutationFn: async (values: RegisterFormValues) => {
      if (values.role === "candidate") {
        const resp = await identityClient.registerCandidate({
          email: values.email,
          password: values.password,
          fullName: values.fullName,
        });
        return { user: resp.user, tokens: resp.tokens, role: "USER_ROLE_CANDIDATE" as const };
      }
      const resp = await identityClient.registerRecruiter({
        email: values.email,
        password: values.password,
        fullName: values.fullName,
      });
      return { user: resp.user, tokens: resp.tokens, role: "USER_ROLE_RECRUITER" as const };
    },
    onSuccess: (data) => {
      const token = data.tokens?.accessToken;
      const user = data.user;
      if (token && user) {
        setAuth(token, { id: user.id, role: data.role });
        toast.success("Account created!");
        router.push(data.role === "USER_ROLE_CANDIDATE" ? "/dashboard" : "/recruiter/company");
      }
    },
    onError: (err: unknown) => {
      const msg =
        err instanceof ConnectError ? err.rawMessage : (err as { message?: string })?.message;
      toast.error(msg || "Registration failed. Please try again.");
    },
  });

  const onSubmit = (values: RegisterFormValues) => registerMutation.mutate(values);

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col">
      <Navigation />
      <div className="flex-1 flex items-center justify-center p-6 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-indigo-600/5 blur-[120px]" />
        <div className="absolute bottom-[-10%] right-[-10%] h-[500px] w-[500px] rounded-full bg-emerald-600/5 blur-[120px]" />

        <Card className="max-w-md w-full border border-border bg-card/60 backdrop-blur-xl p-6">
          <CardHeader className="space-y-1">
            <CardTitle className="text-2xl font-bold font-display text-foreground text-center">
              Create an Account
            </CardTitle>
            <CardDescription className="text-muted-foreground text-center">
              Enter your details to register on the skills-first platform
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
              <div className="grid grid-cols-2 gap-2 p-1 bg-muted border border-border rounded-lg">
                <button
                  type="button"
                  onClick={() => setValue("role", "candidate")}
                  className={`py-2 text-sm font-semibold rounded-md transition-all ${
                    selectedRole === "candidate"
                      ? "bg-primary text-primary-foreground"
                      : "text-muted-foreground hover:text-foreground"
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
                      : "text-muted-foreground hover:text-foreground"
                  }`}
                >
                  Recruiter
                </button>
              </div>

              <div className="space-y-2">
                <Label htmlFor="fullName" className="text-foreground">
                  Full Name
                </Label>
                <Input
                  id="fullName"
                  placeholder="John Doe"
                  className="bg-background border-border text-foreground placeholder:text-muted-foreground focus:border-primary"
                  {...register("fullName")}
                />
                {errors.fullName && (
                  <p className="text-xs text-destructive">{errors.fullName.message}</p>
                )}
              </div>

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
                  placeholder="••••••••"
                  className="bg-background border-border text-foreground placeholder:text-muted-foreground focus:border-primary"
                  {...register("password")}
                />
                {errors.password && (
                  <p className="text-xs text-destructive">{errors.password.message}</p>
                )}
              </div>

              <Button
                type="submit"
                isLoading={registerMutation.isPending}
                className="w-full bg-primary hover:bg-primary/90 text-primary-foreground font-semibold"
                data-testid="register-submit"
              >
                {registerMutation.isPending ? "Registering..." : "Register"}
              </Button>
            </form>

            <div className="text-center text-sm text-muted-foreground">
              Already have an account?{" "}
              <Link href="/login" className="text-primary hover:underline">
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
        <div className="min-h-screen bg-background text-foreground flex items-center justify-center">
          Loading registration...
        </div>
      }
    >
      <RegisterContent />
    </Suspense>
  );
}
