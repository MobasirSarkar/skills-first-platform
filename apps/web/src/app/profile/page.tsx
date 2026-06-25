"use client";

import { Navigation } from "@/components/Navigation";
import { candidateClient } from "@/lib/connect";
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
import { Award, MapPin, User } from "lucide-react";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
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

export default function ProfilePage() {
  const router = useRouter();
  const [candidateId, setCandidateId] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  useEffect(() => {
    const token = localStorage.getItem("token");
    const userId = localStorage.getItem("userId");
    if (!token) {
      router.push("/login");
    } else {
      setCandidateId(userId);
    }
  }, [router]);

  // Query candidate details
  const { data: candidateData, refetch: refetchCandidate } = useQuery({
    queryKey: ["candidate", candidateId],
    queryFn: () => candidateClient.getCandidate({ candidateId: candidateId || "" }),
    enabled: !!candidateId,
  });

  // Query capability profile
  const { data: profileData } = useQuery({
    queryKey: ["candidateCapabilityProfile", candidateId],
    queryFn: () => candidateClient.getCapabilityProfile({ candidateId: candidateId || "" }),
    enabled: !!candidateId,
  });

  const { register, handleSubmit, reset } = useForm<ProfileFormValues>({
    resolver: zodResolver(profileSchema),
    defaultValues: {
      bio: "",
      location: "",
    },
  });

  // Load details into form when candidate data resolves
  useEffect(() => {
    if (candidateData?.candidate) {
      reset({
        bio: candidateData.candidate.bio || "",
        location: candidateData.candidate.location || "",
      });
    }
  }, [candidateData, reset]);

  const updateMutation = useMutation({
    mutationFn: async (values: ProfileFormValues) => {
      setSuccessMsg(null);
      setErrorMsg(null);
      const resp = await candidateClient.updateCandidate({
        candidateId: candidateId || "",
        bio: values.bio,
        location: values.location,
      });
      return resp;
    },
    onSuccess: () => {
      setSuccessMsg("Profile updated successfully!");
      refetchCandidate();
    },
    onError: (err: unknown) => {
      const errorObj = err as { message?: string } | null;
      setErrorMsg(errorObj?.message || "Failed to update profile.");
    },
  });

  const onSubmit = (values: ProfileFormValues) => {
    updateMutation.mutate(values);
  };

  if (!candidateId) return null;

  const candidate = candidateData?.candidate;
  const profile = profileData?.profile;

  return (
    <div className="min-h-screen bg-[#030712] text-white flex flex-col">
      <Navigation />
      <main className="flex-1 max-w-5xl w-full mx-auto p-6 space-y-6 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-indigo-600/5 blur-[120px] pointer-events-none" />

        <div>
          <h1 className="text-3xl font-bold font-display tracking-tight text-white">My Profile</h1>
          <p className="text-sm text-gray-400">
            Manage your professional details and track your demonstrated skills.
          </p>
        </div>

        {successMsg && (
          <div className="bg-success/15 border border-success/20 text-success text-sm p-3 rounded-md">
            {successMsg}
          </div>
        )}
        {errorMsg && (
          <div className="bg-destructive/15 border border-destructive/20 text-destructive text-sm p-3 rounded-md">
            {errorMsg}
          </div>
        )}

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          {/* Left Edit Details Column */}
          <div className="md:col-span-1 space-y-6">
            <Card className="border-white/5 bg-black/40 backdrop-blur-xl p-6">
              <CardHeader className="px-0 pt-0">
                <CardTitle className="text-lg font-bold font-display text-white flex items-center gap-2">
                  <User className="text-indigo-400" />
                  Personal Details
                </CardTitle>
                <CardDescription className="text-gray-400">
                  Update your contact and bio information.
                </CardDescription>
              </CardHeader>
              <CardContent className="px-0 pb-0 space-y-4">
                <div className="space-y-1">
                  <p className="text-gray-500 text-xs">Full Name</p>
                  <p className="text-gray-200 font-medium">{candidate?.fullName || "—"}</p>
                </div>

                <div className="space-y-1">
                  <p className="text-gray-500 text-xs">Email Address</p>
                  <p className="text-gray-200 font-medium">{candidate?.email || "—"}</p>
                </div>

                <form
                  onSubmit={handleSubmit(onSubmit)}
                  className="space-y-4 pt-4 border-t border-white/5"
                >
                  <div className="space-y-2">
                    <Label htmlFor="location" className="text-gray-300">
                      Location
                    </Label>
                    <div className="relative">
                      <MapPin className="absolute left-3 top-3 text-gray-500" size={16} />
                      <Input
                        id="location"
                        placeholder="e.g. San Francisco, CA"
                        className="pl-9 bg-black/50 border-white/10 text-white placeholder-gray-500 focus:border-indigo-500"
                        {...register("location")}
                      />
                    </div>
                  </div>

                  <div className="space-y-2">
                    <Label htmlFor="bio" className="text-gray-300">
                      Bio
                    </Label>
                    <textarea
                      id="bio"
                      rows={4}
                      placeholder="Describe your engineering expertise, background, or goals..."
                      className="w-full bg-black/50 border border-white/10 text-white rounded-md p-3 text-sm focus:border-indigo-500 outline-none"
                      {...register("bio")}
                    />
                  </div>

                  <Button
                    type="submit"
                    disabled={updateMutation.isPending}
                    className="w-full bg-indigo-600 hover:bg-indigo-500 text-white font-semibold"
                  >
                    {updateMutation.isPending ? "Saving..." : "Save Changes"}
                  </Button>
                </form>
              </CardContent>
            </Card>
          </div>

          {/* Right Capabilities Detail Column */}
          <div className="md:col-span-2 space-y-6">
            <Card className="border-white/5 bg-black/40 backdrop-blur-xl p-6">
              <CardHeader className="px-0 pt-0">
                <CardTitle className="text-lg font-bold font-display text-white flex items-center gap-2">
                  <Award className="text-indigo-400" />
                  Capability Breakdown
                </CardTitle>
                <CardDescription className="text-gray-400">
                  Comprehensive listing of all capabilities evaluated through sandbox simulations.
                </CardDescription>
              </CardHeader>
              <CardContent className="px-0 pb-0 space-y-4">
                {profile?.scores && profile.scores.length > 0 ? (
                  <div className="divide-y divide-white/5">
                    {profile.scores.map((s) => (
                      <div
                        key={s.dimension}
                        className="py-4 first:pt-0 last:pb-0 flex items-center justify-between gap-4"
                      >
                        <div className="space-y-1">
                          <h4 className="text-sm font-semibold text-gray-200">
                            {dimensionLabels[s.dimension] || "Unknown Dimension"}
                          </h4>
                          <div className="flex items-center gap-2 text-[10px] text-gray-500 font-mono">
                            <span>Evidence count: {s.evidenceCount}</span>
                            <span>•</span>
                            <span>Confidence: {confidenceLabels[s.confidence] || "Low"}</span>
                          </div>
                        </div>
                        <div className="flex items-center gap-3">
                          <div className="text-right">
                            <span className="font-mono font-extrabold text-indigo-400 text-lg">
                              {s.score}
                            </span>
                            <span className="text-[10px] text-gray-500 font-mono">/100</span>
                          </div>
                        </div>
                      </div>
                    ))}
                  </div>
                ) : (
                  <p className="text-sm text-gray-400 text-center py-12">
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
