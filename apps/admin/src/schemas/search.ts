import * as zod from "zod";

export const uuidLookupSchema = zod.object({
  id: zod
    .string()
    .uuid("Please enter a valid UUID format (e.g., 550e8400-e29b-41d4-a716-446655440000)"),
});

export type UuidLookupFormValues = zod.infer<typeof uuidLookupSchema>;
