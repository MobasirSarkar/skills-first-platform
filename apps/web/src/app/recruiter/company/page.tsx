"use client";

import { Navigation } from "@/components/Navigation";
import { recruiterClient } from "@/lib/connect";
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
import { useMutation, useQuery } from "@tanstack/react-query";
import { Briefcase, ChevronRight, Globe } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import * as zod from "zod";

const companySchema = zod.object({
  name: zod.string().min(2, "Company Name must be at least 2 characters"),
  website: zod.string().url("Must be a valid website URL"),
  description: zod.string().min(10, "Description must be at least 10 characters"),
});

type CompanyFormValues = zod.infer<typeof companySchema>;

export default function RecruiterCompanyPage() {
  const router = useRouter();
  const [recruiterId, setRecruiterId] = useState<string | null>(null);
  const [companyId, setCompanyId] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  useEffect(() => {
    const token = localStorage.getItem("token");
    const role = localStorage.getItem("role");
    const userId = localStorage.getItem("userId");

    if (!token || role !== "USER_ROLE_RECRUITER") {
      router.push("/login");
    } else {
      setRecruiterId(userId);
      setCompanyId(localStorage.getItem("companyId"));
    }
  }, [router]);

  // If company exists, we query company details
  const { data: companyData } = useQuery({
    queryKey: ["company", companyId],
    queryFn: () => recruiterClient.getCompany({ companyId: companyId || "" }),
    enabled: !!companyId,
  });

  const {
    register,
    handleSubmit,
    formState: { errors },
    reset,
  } = useForm<CompanyFormValues>({
    resolver: zodResolver(companySchema),
    defaultValues: {
      name: "",
      website: "",
      description: "",
    },
  });

  // Load details if editing existing company
  useEffect(() => {
    if (companyData?.company) {
      reset({
        name: companyData.company.name || "",
        website: companyData.company.website || "",
        description: companyData.company.description || "",
      });
    }
  }, [companyData, reset]);

  const companyMutation = useMutation({
    mutationFn: async (values: CompanyFormValues) => {
      setErrorMsg(null);
      if (companyId) {
        // Update
        const resp = await recruiterClient.updateCompany({
          companyId,
          name: values.name,
          website: values.website,
          description: values.description,
        });
        return resp.company;
      }
      // Create
      const resp = await recruiterClient.createCompany({
        recruiterUserId: recruiterId || "",
        name: values.name,
        website: values.website,
        description: values.description,
      });
      return resp.company;
    },
    onSuccess: (company) => {
      if (company) {
        localStorage.setItem("companyId", company.id);
        setCompanyId(company.id);
        router.push("/recruiter/jobs");
      }
    },
    onError: (err: unknown) => {
      const errorObj = err as { message?: string } | null;
      setErrorMsg(errorObj?.message || "Failed to save company profile.");
    },
  });

  const onSubmit = (values: CompanyFormValues) => {
    companyMutation.mutate(values);
  };

  if (!recruiterId) return null;

  return (
    <div className="min-h-screen bg-[#030712] text-white flex flex-col">
      <Navigation />
      <main className="flex-1 max-w-4xl w-full mx-auto p-6 space-y-8 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-emerald-600/5 blur-[120px] pointer-events-none" />

        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold font-display tracking-tight text-white">
              Recruiter Console
            </h1>
            <p className="text-sm text-gray-400">Manage your company profile and posting portal.</p>
          </div>
          {companyId && (
            <Button
              size="sm"
              className="bg-emerald-600 hover:bg-emerald-500 text-white font-semibold"
              asChild
            >
              <Link href="/recruiter/jobs">
                Go to Job Openings
                <ChevronRight size={16} />
              </Link>
            </Button>
          )}
        </div>

        {errorMsg && (
          <div className="bg-destructive/15 border border-destructive/20 text-destructive text-sm p-3 rounded-md">
            {errorMsg}
          </div>
        )}

        <Card className="border-white/5 bg-black/40 backdrop-blur-xl p-6">
          <CardHeader className="px-0 pt-0">
            <CardTitle className="text-xl font-bold font-display text-white flex items-center gap-2">
              <Briefcase className="text-emerald-400" />
              {companyId ? "Edit Company Profile" : "Register Your Company"}
            </CardTitle>
            <CardDescription className="text-gray-400">
              {companyId
                ? "Modify the registered details of your organization."
                : "Create an organization profile to start posting engineering jobs and matching capability profiles."}
            </CardDescription>
          </CardHeader>
          <CardContent className="px-0 pb-0">
            <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
              <div className="space-y-2">
                <Label htmlFor="name" className="text-gray-300">
                  Company Name
                </Label>
                <Input
                  id="name"
                  placeholder="Acme Corp"
                  className="bg-black/50 border-white/10 text-white placeholder-gray-500 focus:border-emerald-500"
                  {...register("name")}
                />
                {errors.name && <p className="text-xs text-destructive">{errors.name.message}</p>}
              </div>

              <div className="space-y-2">
                <Label htmlFor="website" className="text-gray-300">
                  Website URL
                </Label>
                <div className="relative">
                  <Globe className="absolute left-3 top-3 text-gray-500" size={16} />
                  <Input
                    id="website"
                    placeholder="https://acme.com"
                    className="pl-9 bg-black/50 border-white/10 text-white placeholder-gray-500 focus:border-emerald-500"
                    {...register("website")}
                  />
                </div>
                {errors.website && (
                  <p className="text-xs text-destructive">{errors.website.message}</p>
                )}
              </div>

              <div className="space-y-2">
                <Label htmlFor="description" className="text-gray-300">
                  Company Description
                </Label>
                <textarea
                  id="description"
                  rows={4}
                  placeholder="Provide a brief overview of your business, tech stack, and workplace culture..."
                  className="w-full bg-black/50 border border-white/10 text-white rounded-md p-3 text-sm focus:border-emerald-500 outline-none"
                  {...register("description")}
                />
                {errors.description && (
                  <p className="text-xs text-destructive">{errors.description.message}</p>
                )}
              </div>

              <Button
                type="submit"
                disabled={companyMutation.isPending}
                className="w-full bg-emerald-600 hover:bg-emerald-500 text-white font-semibold shadow-lg shadow-emerald-600/10"
              >
                {companyMutation.isPending ? "Saving Organization..." : "Save Company Profile"}
              </Button>
            </form>
          </CardContent>
        </Card>
      </main>
    </div>
  );
}
