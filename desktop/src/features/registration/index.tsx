import { zodResolver } from "@hookform/resolvers/zod";
import {
  ArrowRight,
  Check,
  Eye,
  EyeOff,
  LoaderCircle,
  MessageCircle,
} from "lucide-react";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { type RegistrationValues, registrationSchema } from "./schema";

interface RegistrationPageProps {
  /** Connect the Go API here. Reject with a user-safe Error message on failure. */
  onRegister?: (values: RegistrationValues) => Promise<void>;
}

export function RegistrationPage({ onRegister }: RegistrationPageProps) {
  const [showPassword, setShowPassword] = useState(false);
  const [notice, setNotice] = useState("");
  const [completed, setCompleted] = useState(false);
  const {
    register,
    handleSubmit,
    clearErrors,
    formState: { errors, isSubmitting },
    setError,
    resetField,
  } = useForm<RegistrationValues>({
    resolver: zodResolver(registrationSchema),
    mode: "onTouched",
    defaultValues: { username: "", password: "" },
  });

  const submit = async (values: RegistrationValues) => {
    setNotice("");
    clearErrors("root");
    if (!onRegister) {
      setNotice(
        "Всё заполнено верно. Сервер ещё не подключён — аккаунт пока не создан."
      );
      return;
    }
    try {
      await onRegister(values);
      resetField("password");
      setShowPassword(false);
      setCompleted(true);
    } catch (error) {
      setError("root", {
        message:
          error instanceof Error
            ? error.message
            : "Не удалось создать аккаунт. Попробуй ещё раз.",
      });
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
          {completed ? (
            <div className="completion" role="status">
              <span className="completion-icon">
                <Check aria-hidden="true" size={24} />
              </span>
              <h1 id="registration-heading">Ты в Velto.</h1>
              <p>Аккаунт создан. Всё готово к первому разговору.</p>
            </div>
          ) : (
            <>
              <header className="form-heading">
                <h1 id="registration-heading">Создать аккаунт</h1>
                <p>Первый шаг к новому разговору.</p>
              </header>
              <form
                noValidate
                onChange={() => {
                  setNotice("");
                  clearErrors("root");
                }}
                onSubmit={handleSubmit(submit)}
              >
                <fieldset
                  className="registration-fields"
                  disabled={isSubmitting}
                >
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
                      spellCheck={false}
                      {...register("username")}
                    />
                    <p className="field-help" id="username-help">
                      3–32 символа: латинские буквы, цифры и _
                    </p>
                    {errors.username && (
                      <p
                        className="field-error"
                        id="username-error"
                        role="alert"
                      >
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
                        maxLength={128}
                        placeholder="Придумай надёжный пароль"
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
                      От 8 до 128 символов.
                    </p>
                    {errors.password && (
                      <p
                        className="field-error"
                        id="password-error"
                        role="alert"
                      >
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
                        <LoaderCircle
                          aria-hidden="true"
                          className="animate-spin"
                        />
                        Создаём аккаунт…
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
                  {notice && <p className="form-notice">{notice}</p>}
                  {errors.root && (
                    <p className="field-error" role="alert">
                      {errors.root.message}
                    </p>
                  )}
                </div>
              </form>
            </>
          )}
        </div>
        <span aria-hidden="true" className="panel-footer">
          Меньше расстояний. Больше разговоров.
        </span>
      </section>
    </main>
  );
}
