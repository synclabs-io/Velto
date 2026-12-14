import { z } from "zod";

// Provisional frontend rules; align these with the Go API when it is connected.
export const registrationSchema = z.object({
  username: z
    .string()
    .trim()
    .min(3, "Минимум 3 символа в имени пользователя.")
    .max(32, "Не больше 32 символов в имени пользователя.")
    .regex(
      /^[a-zA-Z0-9_]+$/,
      "Используй латинские буквы, цифры и нижнее подчёркивание."
    ),
  password: z
    .string()
    .min(8, "Придумай пароль из 8 или более символов.")
    .max(128, "Пароль должен содержать не больше 128 символов."),
});

export type RegistrationValues = z.infer<typeof registrationSchema>;
