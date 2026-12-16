import { z } from "zod";

export const userSchema = z.object({
  id: z.uuid(),
  username: z.string().min(1),
  created_at: z.iso.datetime(),
  updated_at: z.iso.datetime(),
});

export const sessionSchema = z.object({
  token: z.string().min(1),
  user: userSchema,
});
export type AuthSession = z.infer<typeof sessionSchema>;
