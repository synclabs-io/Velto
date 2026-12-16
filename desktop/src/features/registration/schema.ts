import { z } from "zod";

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
    .refine(
      (value) => Array.from(value).length >= 15,
      "Придумай пароль из 15 или более символов."
    )
    .refine(
      (value) => Array.from(value).length <= 128,
      "Пароль должен содержать не больше 128 символов."
    ),
});

export type RegistrationValues = z.infer<typeof registrationSchema>;
