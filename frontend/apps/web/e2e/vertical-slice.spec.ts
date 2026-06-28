import { expect, test } from "@playwright/test";

test.describe("Candidate Vertical Slice Flow", () => {
  let submissionStatus = "SUBMISSION_STATUS_SUBMITTED";
  let getSubmissionCallCount = 0;

  test.beforeEach(async ({ page }) => {
    // Intercept Connect RPC calls (POST requests to localhost:8080/skills.*)
    await page.route("**/skills.auth.v1.IdentityService/RegisterCandidate", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          user: {
            id: "mock-candidate-123",
            email: "john.doe@example.com",
            role: "CANDIDATE",
            createdAt: new Date().toISOString(),
          },
          tokens: {
            accessToken: "mock-access-token",
            refreshToken: "mock-refresh-token",
            expiresAt: new Date(Date.now() + 3600 * 1000).toISOString(),
          },
        }),
      });
    });

    await page.route("**/skills.auth.v1.IdentityService/Login", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          user: {
            id: "mock-candidate-123",
            email: "john.doe@example.com",
            role: "CANDIDATE",
          },
          tokens: {
            accessToken: "mock-access-token",
            refreshToken: "mock-refresh-token",
          },
        }),
      });
    });

    await page.route("**/skills.assessment.v1.AssessmentService/ListAssessments", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          assessments: [
            {
              id: "assessment-abc",
              title: "Incident Simulation: Database Outage",
              description: "Investigate and resolve a critical database outage in production.",
              difficulty: 5,
              durationMinutes: 45,
              category: "ASSESSMENT_CATEGORY_INCIDENT_SIMULATION",
              capabilityDimensions: [
                "CAPABILITY_DIMENSION_DATABASE_OPTIMIZATION",
                "CAPABILITY_DIMENSION_RELIABILITY_ENGINEERING",
              ],
            },
          ],
          page: {
            totalItems: 1,
            totalPages: 1,
            currentPage: 1,
          },
        }),
      });
    });

    await page.route("**/skills.assessment.v1.AssessmentService/GetAssessment", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          assessment: {
            id: "assessment-abc",
            title: "Incident Simulation: Database Outage",
            description: "Investigate and resolve a critical database outage in production.",
            difficulty: 5,
            durationMinutes: 45,
            category: "ASSESSMENT_CATEGORY_INCIDENT_SIMULATION",
            capabilityDimensions: [
              "CAPABILITY_DIMENSION_DATABASE_OPTIMIZATION",
              "CAPABILITY_DIMENSION_RELIABILITY_ENGINEERING",
            ],
            tasks: [
              {
                id: "task-1",
                assessmentId: "assessment-abc",
                description: "Analyze slow query logs and suggest indexes.",
                order: 1,
                submissionType: "SUBMISSION_TYPE_SQL",
              },
            ],
            resources: [
              {
                id: "resource-1",
                assessmentId: "assessment-abc",
                name: "Slow Query Log",
                type: "RESOURCE_TYPE_LOGS",
                content: "SELECT * FROM users WHERE active = true;",
              },
            ],
          },
        }),
      });
    });

    await page.route("**/skills.assessment.v1.AssessmentService/StartAssessment", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          submission: {
            id: "submission-xyz",
            assessmentId: "assessment-abc",
            candidateId: "mock-candidate-123",
            status: "SUBMISSION_STATUS_IN_PROGRESS",
            startedAt: new Date().toISOString(),
            taskSubmissions: [],
          },
        }),
      });
    });

    await page.route(
      "**/skills.assessment.v1.AssessmentService/SubmitAssessment",
      async (route) => {
        getSubmissionCallCount = 0; // reset for polling transition
        submissionStatus = "SUBMISSION_STATUS_SUBMITTED";
        await route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            submission: {
              id: "submission-xyz",
              assessmentId: "assessment-abc",
              candidateId: "mock-candidate-123",
              status: "SUBMISSION_STATUS_SUBMITTED",
              startedAt: new Date().toISOString(),
              submittedAt: new Date().toISOString(),
            },
          }),
        });
      },
    );

    await page.route("**/skills.assessment.v1.AssessmentService/GetSubmission", async (route) => {
      getSubmissionCallCount++;
      if (getSubmissionCallCount >= 2) {
        submissionStatus = "SUBMISSION_STATUS_EVALUATED";
      }
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          submission: {
            id: "submission-xyz",
            assessmentId: "assessment-abc",
            candidateId: "mock-candidate-123",
            status: submissionStatus,
            startedAt: new Date().toISOString(),
            submittedAt: new Date().toISOString(),
          },
        }),
      });
    });

    await page.route(
      "**/skills.assessment.v1.AssessmentService/ListMySubmissions",
      async (route) => {
        const submissions = [];
        if (getSubmissionCallCount > 0) {
          submissions.push({
            id: "submission-xyz",
            assessmentId: "assessment-abc",
            candidateId: "mock-candidate-123",
            status: submissionStatus,
            startedAt: new Date().toISOString(),
            submittedAt: new Date().toISOString(),
          });
        }
        await route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            submissions,
            page: {
              totalItems: submissions.length,
              totalPages: 1,
              currentPage: 1,
            },
          }),
        });
      },
    );

    await page.route(
      "**/skills.candidate.v1.CandidateService/GetCapabilityProfile",
      async (route) => {
        const hasScores = submissionStatus === "SUBMISSION_STATUS_EVALUATED";
        await route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            profile: {
              candidateId: "mock-candidate-123",
              scores: hasScores
                ? [
                    {
                      dimension: "CAPABILITY_DIMENSION_DATABASE_OPTIMIZATION",
                      score: 85,
                      confidence: "CAPABILITY_CONFIDENCE_HIGH",
                      evidenceCount: 1,
                      lastEvaluatedAt: new Date().toISOString(),
                    },
                    {
                      dimension: "CAPABILITY_DIMENSION_RELIABILITY_ENGINEERING",
                      score: 75,
                      confidence: "CAPABILITY_CONFIDENCE_MEDIUM",
                      evidenceCount: 1,
                      lastEvaluatedAt: new Date().toISOString(),
                    },
                  ]
                : [],
              overallScore: hasScores ? 80 : 0,
              overallConfidence: hasScores
                ? "CAPABILITY_CONFIDENCE_HIGH"
                : "CAPABILITY_CONFIDENCE_UNSPECIFIED",
              lastEvaluatedAt: hasScores ? new Date().toISOString() : null,
            },
          }),
        });
      },
    );

    await page.route("**/skills.candidate.v1.CandidateService/GetCandidate", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          candidate: {
            id: "mock-candidate-123",
            fullName: "John Doe",
            email: "john.doe@example.com",
            bio: "",
            location: "",
            createdAt: new Date().toISOString(),
            updatedAt: new Date().toISOString(),
          },
        }),
      });
    });

    // Fallback handler to resolve any other RPC calls
    await page.route("**/skills.*.*Service/**", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: "{}",
      });
    });
  });

  test("should walk through the complete candidate vertical slice flow", async ({ page }) => {
    // 1. Go to register page
    await page.goto("/register");
    await expect(page).toHaveURL(/.*register/);

    // 2. Register candidate
    await page.fill('input[name="fullName"]', "John Doe");
    await page.fill('input[name="email"]', "john.doe@example.com");
    await page.fill('input[name="password"]', "password123");

    const submitBtn = page.locator('[data-testid="register-submit"], button[type="submit"]');
    await submitBtn.click();

    // 3. Confirm we are on the dashboard
    await expect(page).toHaveURL(/.*dashboard/);

    // 4. Check that available assessments are visible and clickable
    const assessmentLink = page
      .locator('a[href^="/assessments/"], [data-testid="assessment-card-link"]')
      .first();
    await expect(assessmentLink).toBeVisible();
    await assessmentLink.click();

    // 5. Check assessment details page
    await expect(page).toHaveURL(/\/assessments\/[a-zA-Z0-9_-]+/);

    const startBtn = page.locator(
      '[data-testid="start-assessment-btn"], button:has-text("Start Assessment")',
    );
    await expect(startBtn).toBeVisible();
    await startBtn.click();

    // 6. Complete and submit the assessment
    await expect(page).toHaveURL(/\/assessments\/[a-zA-Z0-9_-]+\/take/);

    const taskTextarea = page
      .locator('textarea[name^="task-"], [data-testid^="task-input-"]')
      .first();
    await expect(taskTextarea).toBeVisible();
    await taskTextarea.fill("SELECT * FROM users WHERE active = true;");

    const submitAssessmentBtn = page.locator(
      '[data-testid="submit-assessment-btn"], button:has-text("Submit Assessment")',
    );
    await expect(submitAssessmentBtn).toBeVisible();
    await submitAssessmentBtn.click();

    // 7. Redirected back to dashboard to poll status
    await expect(page).toHaveURL(/.*dashboard/);

    // 8. Poll/Wait until the submission status is EVALUATED and scores are visible
    // In our mock, status becomes EVALUATED on subsequent fetches.
    // Triggering a reload to simulate polling/fetching of updated stats.
    await page.reload();

    // Verify overall score is visible and correct
    const overallScoreLoc = page.locator('[data-testid="overall-score"]');
    await expect(overallScoreLoc).toBeVisible({ timeout: 10000 });
    await expect(overallScoreLoc).not.toBeEmpty();
    const scoreText = await overallScoreLoc.innerText();
    expect(Number.parseInt(scoreText.trim(), 10)).toBe(80);
  });
});
