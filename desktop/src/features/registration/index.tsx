import { zodResolver } from "@hookform/resolvers/zod";
import {
  ArrowRight,
  Eye,
  EyeOff,
  LoaderCircle,
  MessageCircle,
} from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useForm } from "react-hook-form";
import { useNavigate } from "react-router";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useSession } from "@/features/auth/session";
import { RegistrationError, registerAccount } from "./api";
import { type RegistrationValues, registrationSchema } from "./schema";

export function RegistrationPage() {
  const [showPassword, setShowPassword] = useState(false);
  const inFlight = useRef(false);
  const fieldToFocus = useRef<"username" | "password" | null>(null);
  const navigate = useNavigate();
  const { signIn } = useSession();
  const {
    register,
    handleSubmit,
    clearErrors,
    formState: { errors, isSubmitting },
    setError,
    setFocus,
    resetField,
  } = useForm<RegistrationValues>({
    resolver: zodResolver(registrationSchema),
    mode: "onTouched",
    defaultValues: { username: "", password: "" },
  });

  useEffect(() => {
    document.title = "Velto — Создать аккаунт";
  }, []);

  useEffect(() => {
    if (!isSubmitting && fieldToFocus.current) {
      setFocus(fieldToFocus.current);
      fieldToFocus.current = null;
    }
  }, [isSubmitting, setFocus]);

  const submit = async (values: RegistrationValues) => {
    if (inFlight.current) {
      return;
    }
    inFlight.current = true;
    clearErrors("root");
    try {
      const session = await registerAccount(values);
      const persisted = signIn(session);
      resetField("password");
      setShowPassword(false);
      toast.success("Аккаунт создан", {
        description: `Добро пожаловать в Velto, ${session.user.username}!`,
      });
      if (!persisted) {
        toast.info("Вход сохранён до закрытия приложения", {
          description: "Хранилище на этом устройстве недоступно.",
        });
      }
      navigate("/chats", { replace: true });
    } catch (error) {
      if (error instanceof RegistrationError && error.field) {
        fieldToFocus.current = error.field;
        setError(error.field, { type: "server", message: error.message });
      } else {
        setError("root", {
          message:
            error instanceof RegistrationError
              ? error.message
              : "Не удалось создать аккаунт. Попробуй ещё раз.",
        });
      }
    } finally {
      inFlight.current = false;
    }
  };

  return (
    <main className="registration-shell">
      <section aria-label="Добро пожаловать в Velto" className="welcome-panel">
        <a aria-label="Velto — главная" className="brand" href="/">
          <MessageCircle
            aria-hidden="true"
            className="brand-mark"
            strokeWidth={1.6}
          />
          <span>velto</span>
        </a>
        <div className="welcome-copy">
          <h2>
            Ближе
            <br /> друг к другу<span className="welcome-period">.</span>
          </h2>
          <p>
            Для разговоров, которые хочется
            <br className="desktop-break" /> продолжить.
          </p>
        </div>
        <p className="welcome-footer">Каждый разговор начинается с «привет».</p>
      </section>
      <section
        aria-labelledby="registration-heading"
        className="registration-panel"
      >
        <div className="registration-content">
          <header className="form-heading">
            <h1 id="registration-heading">Создать аккаунт</h1>
            <p>Первый шаг к новому разговору.</p>
          </header>
          <form
            noValidate
            onChange={() => clearErrors("root")}
            onSubmit={handleSubmit(submit)}
          >
            <fieldset className="registration-fields" disabled={isSubmitting}>
              <legend className="sr-only">Данные нового аккаунта</legend>
              <div className="form-field">
                <label htmlFor="username">Имя пользователя</label>
                <Input
                  aria-describedby={
                    errors.username
                      ? "username-help username-error"
                      : "username-help"
                  }
                  aria-invalid={Boolean(errors.username)}
                  autoCapitalize="none"
                  autoComplete="username"
                  autoCorrect="off"
                  id="username"
                  maxLength={32}
                  placeholder="Как тебя называть?"
                  required
                  spellCheck={false}
                  {...register("username")}
                />
                <p className="field-help" id="username-help">
                  3–32 символа: латинские буквы, цифры и _
                </p>
                {errors.username && (
                  <p className="field-error" id="username-error" role="alert">
                    {errors.username.message}
                  </p>
                )}
              </div>
              <div className="form-field">
                <label htmlFor="password">Пароль</label>
                <div className="password-input">
                  <Input
                    aria-describedby={
                      errors.password
                        ? "password-help password-error"
                        : "password-help"
                    }
                    aria-invalid={Boolean(errors.password)}
                    autoComplete="new-password"
                    className="pr-12"
                    id="password"
                    placeholder="Придумай надёжный пароль"
                    required
                    type={showPassword ? "text" : "password"}
                    {...register("password")}
                  />
                  <Button
                    aria-controls="password"
                    aria-label={
                      showPassword ? "Скрыть пароль" : "Показать пароль"
                    }
                    aria-pressed={showPassword}
                    className="password-toggle"
                    onClick={() => setShowPassword((visible) => !visible)}
                    size="icon"
                    type="button"
                    variant="ghost"
                  >
                    {showPassword ? (
                      <EyeOff aria-hidden="true" />
                    ) : (
                      <Eye aria-hidden="true" />
                    )}
                  </Button>
                </div>
                <p className="field-help" id="password-help">
                  От 15 до 128 символов. Можно использовать пробелы.
                </p>
                {errors.password && (
                  <p className="field-error" id="password-error" role="alert">
                    {errors.password.message}
                  </p>
                )}
              </div>
              <Button
                aria-busy={isSubmitting}
                className="submit-button"
                disabled={isSubmitting}
                type="submit"
              >
                {isSubmitting ? (
                  <>
                    <span>Создаём аккаунт…</span>
                    <LoaderCircle aria-hidden="true" className="animate-spin" />
                  </>
                ) : (
                  <>
                    Создать аккаунт
                    <ArrowRight aria-hidden="true" />
                  </>
                )}
              </Button>
            </fieldset>
            <div
              aria-atomic="true"
              aria-live="polite"
              className="form-feedback"
            >
              {errors.root && (
                <p className="field-error" role="alert">
                  {errors.root.message}
                </p>
              )}
            </div>
          </form>
        </div>
        <span aria-hidden="true" className="panel-footer">
          Меньше расстояний. Больше разговоров.
        </span>
      </section>
    </main>
  );
}
