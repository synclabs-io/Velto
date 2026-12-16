import { z } from "zod";
import { createEnv } from "@/lib/create-env";

const EnvSchema = z.object({
  // Note: the key in .env file should be prefixed with VITE_.
  API_URL: z
    .url()
    .refine((value) => ["http:", "https:"].includes(new URL(value).protocol))
    .default("http://127.0.0.1:8080"),
});

const env = createEnv(EnvSchema) as z.TypeOf<typeof EnvSchema>;
export default env;
