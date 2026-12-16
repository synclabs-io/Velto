import {
  Check,
  Copy,
  LogOut,
  MessageCircle,
  MessagesSquare,
  Search,
  SearchX,
  SquarePen,
  X,
} from "lucide-react";
import { type ReactNode, useEffect, useRef, useState } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { useSession } from "@/features/auth/session";

function Hint({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Tooltip>
      <TooltipTrigger asChild>{children}</TooltipTrigger>
      <TooltipContent side="right" sideOffset={12}>
        {label}
      </TooltipContent>
    </Tooltip>
  );
}

export function ChatsPage() {
  const { session, signOut } = useSession();
  const [query, setQuery] = useState("");
  const [listOpen, setListOpen] = useState(false);
  const [copied, setCopied] = useState(false);
  const searchRef = useRef<HTMLInputElement>(null);
  const navigate = useNavigate();
  const hasQuery = query.trim().length > 0;

  useEffect(() => {
    document.title = "Velto — Чаты";
    function handleShortcut(event: KeyboardEvent) {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        setListOpen(true);
        requestAnimationFrame(() => searchRef.current?.focus());
      }
      if (event.key === "Escape") {
        setListOpen(false);
      }
    }
    window.addEventListener("keydown", handleShortcut);
    return () => window.removeEventListener("keydown", handleShortcut);
  }, []);

  useEffect(() => {
    if (!copied) {
      return;
    }
    const timeout = window.setTimeout(() => setCopied(false), 2000);
    return () => window.clearTimeout(timeout);
  }, [copied]);

  if (!session) {
    return null;
  }
  const { user } = session;
  const initial = user.username.slice(0, 1).toUpperCase();

  async function copyUsername() {
    if (!session) {
      return;
    }
    try {
      await navigator.clipboard.writeText(session.user.username);
      setCopied(true);
      toast.success("Имя пользователя скопировано");
    } catch {
      toast.error("Не удалось скопировать имя", {
        description: "Открой профиль и выдели его вручную.",
      });
    }
  }

  function openChats() {
    setListOpen((open) => !open);
    requestAnimationFrame(() => searchRef.current?.focus());
  }

  function leaveAccount() {
    signOut();
    navigate("/", { replace: true });
    toast("Вход на этом устройстве сброшен");
  }

  return (
    <main className="chat-shell" data-list-open={listOpen}>
      <nav aria-label="Навигация Velto" className="chat-rail">
        <a aria-label="Velto — чаты" className="chat-logo" href="/chats">
          <MessageCircle aria-hidden="true" size={27} strokeWidth={1.6} />
        </a>
        <div className="chat-rail-links">
          <Hint label="Чаты · Ctrl+K">
            <Button
              aria-current="page"
              aria-label="Список чатов"
              className="rail-button rail-button-active"
              onClick={openChats}
              size="icon"
              variant="ghost"
            >
              <MessagesSquare aria-hidden="true" size={21} />
            </Button>
          </Hint>
        </div>
        <div className="chat-account">
          <Dialog>
            <DialogTrigger asChild>
              <button
                aria-label={`Открыть профиль ${user.username}`}
                className="account-avatar"
                type="button"
              >
                {initial}
              </button>
            </DialogTrigger>
            <DialogContent>
              <div aria-hidden="true" className="profile-avatar">
                {initial}
              </div>
              <DialogTitle className="profile-title">Твой профиль</DialogTitle>
              <DialogDescription className="profile-description">
                Данные твоего аккаунта в Velto.
              </DialogDescription>
              <div className="profile-fields">
                <label htmlFor="profile-username">Имя пользователя</label>
                <div className="profile-username-row">
                  <Input
                    id="profile-username"
                    onFocus={(event) => event.target.select()}
                    readOnly
                    value={user.username}
                  />
                  <Button
                    aria-label="Скопировать имя из профиля"
                    onClick={copyUsername}
                    size="icon"
                    variant="outline"
                  >
                    <Copy aria-hidden="true" />
                  </Button>
                </div>
                <span className="profile-meta-label">Дата регистрации</span>
                <p className="profile-date">
                  {new Intl.DateTimeFormat("ru-RU", {
                    day: "numeric",
                    month: "long",
                    year: "numeric",
                  }).format(new Date(user.created_at))}
                </p>
              </div>
              <div className="profile-footer">
                <p>Выход удалит данные входа с этого устройства.</p>
                <Button onClick={leaveAccount} variant="outline">
                  <LogOut aria-hidden="true" />
                  Выйти на устройстве
                </Button>
              </div>
            </DialogContent>
          </Dialog>
        </div>
      </nav>

      <aside aria-label="Список чатов" className="chat-sidebar">
        <header className="chat-sidebar-header">
          <h1>Сообщения</h1>
          <Button
            aria-label="Новый чат — пока недоступно"
            disabled
            size="icon"
            title="Новые диалоги появятся в следующем обновлении"
            variant="ghost"
          >
            <SquarePen aria-hidden="true" />
          </Button>
          <Button
            aria-label="Закрыть список чатов"
            className="mobile-list-close"
            onClick={() => setListOpen(false)}
            size="icon"
            variant="ghost"
          >
            <X aria-hidden="true" />
          </Button>
        </header>
        <div className="chat-search">
          <Search aria-hidden="true" className="chat-search-icon" size={16} />
          <Input
            aria-label="Поиск по чатам"
            className="chat-search-input"
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Поиск по чатам"
            ref={searchRef}
            value={query}
          />
          {query && (
            <Button
              aria-label="Очистить поиск"
              className="chat-search-clear"
              onClick={() => {
                setQuery("");
                searchRef.current?.focus();
              }}
              size="icon-sm"
              variant="ghost"
            >
              <X aria-hidden="true" />
            </Button>
          )}
        </div>
        <div aria-live="polite" className="chat-list-empty">
          {hasQuery ? (
            <SearchX aria-hidden="true" size={28} strokeWidth={1.4} />
          ) : (
            <MessageCircle aria-hidden="true" size={28} strokeWidth={1.4} />
          )}
          <h2>{hasQuery ? "Ничего не найдено" : "Пока нет чатов"}</h2>
          <p>
            {hasQuery
              ? "Попробуй другое имя или очисти поиск."
              : "Твои разговоры появятся здесь."}
          </p>
          {hasQuery && (
            <Button
              onClick={() => {
                setQuery("");
                searchRef.current?.focus();
              }}
              variant="link"
            >
              Очистить поиск
            </Button>
          )}
        </div>
        <footer className="chat-sidebar-footer">
          <span className="account-caption">Твой аккаунт</span>
          <span className="sidebar-username">@{user.username}</span>
        </footer>
      </aside>

      <section aria-labelledby="chat-welcome-title" className="chat-main">
        <header className="chat-main-header">
          <MessagesSquare aria-hidden="true" size={17} />
          <span>Чаты</span>
        </header>
        <div className="chat-empty-conversation">
          <div className="chat-empty-inner">
            <MessagesSquare
              aria-hidden="true"
              className="chat-empty-glyph"
              size={72}
              strokeWidth={1}
            />
            <h2 id="chat-welcome-title">
              Разговоры начинаются
              <br />с простого «привет».
            </h2>
            <p className="chat-greeting">
              Добро пожаловать, <span>{user.username}</span>.
            </p>
            <p className="chat-empty-description">
              Здесь будут твои переписки.
              <br />
              Пока можно поделиться своим именем.
            </p>
            <Button className="chat-copy-button" onClick={copyUsername}>
              {copied ? (
                <Check aria-hidden="true" />
              ) : (
                <Copy aria-hidden="true" />
              )}
              {copied ? "Имя скопировано" : "Скопировать имя"}
            </Button>
            <span className="chat-own-username">@{user.username}</span>
          </div>
        </div>
        <footer className="chat-main-footer">
          <MessageCircle aria-hidden="true" size={14} />
          <span>Твоё место для общения.</span>
        </footer>
      </section>
    </main>
  );
}
