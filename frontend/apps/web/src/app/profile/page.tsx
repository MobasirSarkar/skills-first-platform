"use client";

import { AuthGuard } from "@/components/AuthGuard";
import { Navigation } from "@/components/Navigation";
import { candidateClient } from "@/lib/connect";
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
  Skeleton,
} from "@skills-first/ui";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Award, MapPin, User } from "lucide-react";
import { useEffect } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import * as zod from "zod";

const profileSchema = zod.object({
  bio: zod.string().max(500, "Bio must be under 500 characters"),
  location: zod.string().max(100, "Location must be under 100 characters"),
});

type ProfileFormValues = zod.infer<typeof profileSchema>;

const dimensionLabels: Record<number | string, string> = {
  1: "Problem Solving",
  2: "Debugging",
  3: "API Design",
  4: "Database Engineering",
  5: "System Design",
  6: "Distributed Systems",
  7: "Reliability Engineering",
  8: "Security",
  9: "Code Quality",
  10: "Testing",
  11: "Communication",
  12: "Delivery",
  CAPABILITY_DIMENSION_PROBLEM_SOLVING: "Problem Solving",
  CAPABILITY_DIMENSION_DEBUGGING: "Debugging",
  CAPABILITY_DIMENSION_API_DESIGN: "API Design",
  CAPABILITY_DIMENSION_DATABASE_ENGINEERING: "Database Engineering",
  CAPABILITY_DIMENSION_SYSTEM_DESIGN: "System Design",
  CAPABILITY_DIMENSION_DISTRIBUTED_SYSTEMS: "Distributed Systems",
  CAPABILITY_DIMENSION_RELIABILITY_ENGINEERING: "Reliability Engineering",
  CAPABILITY_DIMENSION_SECURITY: "Security",
  CAPABILITY_DIMENSION_CODE_QUALITY: "Code Quality",
  CAPABILITY_DIMENSION_TESTING: "Testing",
  CAPABILITY_DIMENSION_COMMUNICATION: "Communication",
  CAPABILITY_DIMENSION_DELIVERY: "Delivery",
};

const confidenceLabels: Record<number | string, string> = {
  0: "Unspecified",
  1: "Low",
  2: "Medium",
  3: "High",
  4: "Verified",
  CAPABILITY_CONFIDENCE_UNSPECIFIED: "Unspecified",
  CAPABILITY_CONFIDENCE_LOW: "Low",
  CAPABILITY_CONFIDENCE_MEDIUM: "Medium",
  CAPABILITY_CONFIDENCE_HIGH: "High",
  CAPABILITY_CONFIDENCE_VERIFIED: "Verified",
};

function ProfileContent() {
  const candidateId = useAuthStore((s) => s.user?.id ?? null);

  const {
    data: candidateData,
    isLoading: loadingCandidate,
    refetch: refetchCandidate,
  } = useQuery({
    queryKey: ["candidate", candidateId],
    queryFn: () => candidateClient.getCandidate({ candidateId: candidateId ?? "" }),
    enabled: !!candidateId,
  });

  const { data: profileData, isLoading: loadingProfile } = useQuery({
    queryKey: ["candidateCapabilityProfile", candidateId],
    queryFn: () => candidateClient.getCapabilityProfile({ candidateId: candidateId ?? "" }),
    enabled: !!candidateId,
  });

  const { register, handleSubmit, reset } = useForm<ProfileFormValues>({
    resolver: zodResolver(profileSchema),
    defaultValues: { bio: "", location: "" },
  });

  useEffect(() => {
    if (candidateData?.candidate) {
      reset({
        bio: candidateData.candidate.bio || "",
        location: candidateData.candidate.location || "",
      });
    }
  }, [candidateData, reset]);

  const updateMutation = useMutation({
    mutationFn: (values: ProfileFormValues) =>
      candidateClient.updateCandidate({
        candidateId: candidateId ?? "",
        bio: values.bio,
        location: values.location,
      }),
    onSuccess: () => {
      toast.success("Profile updated!");
      refetchCandidate();
    },
    onError: (err: unknown) => {
      const msg =
        err instanceof ConnectError ? err.rawMessage : (err as { message?: string })?.message;
      toast.error(msg || "Failed to update profile.");
    },
  });

  if (loadingCandidate || loadingProfile) {
    return (
      <div className="min-h-screen bg-background text-foreground flex flex-col">
        <Navigation />
        <main className="flex-1 max-w-5xl w-full mx-auto p-6 space-y-6">
          <Skeleton className="h-9 w-48" />
          <Skeleton className="h-4 w-72" />
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <Skeleton className="h-80" />
            <Skeleton className="h-80 md:col-span-2" />
          </div>
        </main>
      </div>
    );
  }

  const candidate = candidateData?.candidate;
  const profile = profileData?.profile;

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col">
      <Navigation />
      <main className="flex-1 max-w-5xl w-full mx-auto p-6 space-y-6 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-indigo-600/5 blur-[120px] pointer-events-none" />

        <div>
          <h1 className="text-3xl font-bold font-display tracking-tight text-foreground">
            My Profile
          </h1>
          <p className="text-sm text-muted-foreground">
            Manage your professional details and track your demonstrated skills.
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          {/* Personal Details */}
          <div className="md:col-span-1 space-y-6">
            <Card className="border-border bg-card/60 backdrop-blur-xl p-6">
              <CardHeader className="px-0 pt-0">
                <CardTitle className="text-lg font-bold font-display text-foreground flex items-center gap-2">
                  <User className="text-primary" />
                  Personal Details
                </CardTitle>
                <CardDescription className="text-muted-foreground">
                  Update your contact and bio information.
                </CardDescription>
              </CardHeader>
              <CardContent className="px-0 pb-0 space-y-4">
                <div className="space-y-1">
                  <p className="text-muted-foreground text-xs">Full Name</p>
                  <p className="text-foreground font-medium">{candidate?.fullName || "—"}</p>
                </div>

                <div className="space-y-1">
                  <p className="text-muted-foreground text-xs">Email Address</p>
                  <p className="text-foreground font-medium">{candidate?.email || "—"}</p>
                </div>

                <form
                  onSubmit={handleSubmit((values) => updateMutation.mutate(values))}
                  className="space-y-4 pt-4 border-t border-border"
                >
                  <div className="space-y-2">
                    <Label htmlFor="location" className="text-foreground">
                      Location
                    </Label>
                    <div className="relative">
                      <MapPin className="absolute left-3 top-3 text-muted-foreground" size={16} />
                      <Input
                        id="location"
                        placeholder="e.g. San Francisco, CA"
                        className="pl-9 bg-background border-border text-foreground placeholder:text-muted-foreground focus:border-primary"
                        {...register("location")}
                      />
                    </div>
                  </div>

                  <div className="space-y-2">
                    <Label htmlFor="bio" className="text-foreground">
                      Bio
                    </Label>
                    <textarea
                      id="bio"
                      rows={4}
                      placeholder="Describe your engineering expertise, background, or goals..."
                      className="w-full bg-background border border-border text-foreground rounded-md p-3 text-sm focus:border-primary outline-none placeholder:text-muted-foreground"
                      {...register("bio")}
                    />
                  </div>

                  <Button
                    type="submit"
                    isLoading={updateMutation.isPending}
                    className="w-full bg-primary hover:bg-primary/90 text-primary-foreground font-semibold"
                  >
                    {updateMutation.isPending ? "Saving..." : "Save Changes"}
                  </Button>
                </form>
              </CardContent>
            </Card>
          </div>

          {/* Capability Breakdown */}
          <div className="md:col-span-2 space-y-6">
            <Card className="border-border bg-card/60 backdrop-blur-xl p-6">
              <CardHeader className="px-0 pt-0">
                <CardTitle className="text-lg font-bold font-display text-foreground flex items-center gap-2">
                  <Award className="text-primary" />
                  Capability Breakdown
                </CardTitle>
                <CardDescription className="text-muted-foreground">
                  Comprehensive listing of all capabilities evaluated through sandbox simulations.
                </CardDescription>
              </CardHeader>
              <CardContent className="px-0 pb-0 space-y-4">
                {profile?.scores && profile.scores.length > 0 ? (
                  <div className="divide-y divide-border">
                    {profile.scores.map((s) => (
                      <div
                        key={s.dimension}
                        className="py-4 first:pt-0 last:pb-0 flex items-center justify-between gap-4"
                      >
                        <div className="space-y-1">
                          <h4 className="text-sm font-semibold text-foreground">
                            {dimensionLabels[s.dimension] || "Unknown Dimension"}
                          </h4>
                          <div className="flex items-center gap-2 text-[10px] text-muted-foreground font-mono">
                            <span>Evidence count: {s.evidenceCount}</span>
                            <span>•</span>
                            <span>Confidence: {confidenceLabels[s.confidence] || "Low"}</span>
                          </div>
                        </div>
                        <div className="text-right">
                          <span className="font-mono font-extrabold text-primary text-lg">
                            {s.score}
                          </span>
                          <span className="text-[10px] text-muted-foreground font-mono">/100</span>
                        </div>
                      </div>
                    ))}
                  </div>
                ) : (
                  <p className="text-sm text-muted-foreground text-center py-12">
                    No capabilities evaluated yet. Complete simulations to build your score
                    breakdown.
                  </p>
                )}
              </CardContent>
            </Card>
          </div>
        </div>
      </main>
    </div>
  );
}

export default function ProfilePage() {
  return (
    <AuthGuard requiredRole="USER_ROLE_CANDIDATE">
      <ProfileContent />
    </AuthGuard>
  );
}
