import { z } from "zod";
import env from "@/config/env";
import { type AuthSession, userSchema } from "@/features/auth/schema";
import type { RegistrationValues } from "./schema";

const REGISTRATION_URL = `${env.API_URL.replace(/\/$/, "")}/api/v1/auth/register`;

const registrationResponseSchema = z.object({
  success: z.literal(true),
  session: z.string().min(1),
  user: userSchema,
});
const apiErrorSchema = z.object({
  message: z.string().optional(),
  error: z.string().optional(),
  field: z.enum(["username", "password"]).optional(),
});

export class RegistrationError extends Error {
  readonly field?: "username" | "password";
  constructor(message: string, field?: "username" | "password") {
    super(message);
    this.name = "RegistrationError";
    this.field = field;
  }
}

export async function registerAccount(
  values: RegistrationValues
): Promise<AuthSession> {
  let response: Response;
  try {
    response = await fetch(REGISTRATION_URL, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      credentials: "omit",
      body: JSON.stringify(values),
      signal: AbortSignal.timeout(20_000),
    });
  } catch {
    throw new RegistrationError(
      "Не удалось получить ответ сервера. Проверь подключение и попробуй ещё раз."
    );
  }
  let body: unknown;
  try {
    body = await response.json();
  } catch {
    throw new RegistrationError(
      "Сервер вернул непонятный ответ. Попробуй позже."
    );
  }
  if (!response.ok) {
    if (response.status >= 500) {
      throw new RegistrationError(
        "Сейчас не удалось создать аккаунт. Попробуй позже."
      );
    }
    const parsed = apiErrorSchema.safeParse(body);
    throw new RegistrationError(
      parsed.success
        ? (parsed.data.message ??
            parsed.data.error ??
            "Не удалось создать аккаунт.")
        : "Не удалось создать аккаунт.",
      parsed.success ? parsed.data.field : undefined
    );
  }
  const parsed = registrationResponseSchema.safeParse(body);
  if (!parsed.success) {
    throw new RegistrationError(
      "Не удалось прочитать данные аккаунта. Попробуй позже."
    );
  }
  return { token: parsed.data.session, user: parsed.data.user };
}
