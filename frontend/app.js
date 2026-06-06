const { useEffect, useMemo, useState } = React;

const api = {
  async request(path, options = {}, token = "") {
    const headers = { "Content-Type": "application/json", ...(options.headers || {}) };
    if (token) {
      headers.Authorization = `Bearer ${token}`;
    }
    const response = await fetch(path, { ...options, headers });
    const text = await response.text();
    const data = text ? JSON.parse(text) : null;
    if (!response.ok) {
      throw new Error(data?.error || `HTTP ${response.status}`);
    }
    return data;
  },
};

function App() {
  const [token, setToken] = useState(localStorage.getItem("bank_token") || "");
  const [status, setStatus] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [tab, setTab] = useState("accounts");
  const [accounts, setAccounts] = useState([]);
  const [cards, setCards] = useState([]);
  const [analytics, setAnalytics] = useState(null);
  const [schedule, setSchedule] = useState([]);
  const [keyRate, setKeyRate] = useState(null);

  const accountOptions = useMemo(() => accounts.map((a) => ({ value: a.id, label: `${a.id} | ${money(a.balance)}` })), [accounts]);

  useEffect(() => {
    if (token) {
      refreshAll();
    }
  }, [token]);

  async function run(action, success = "Готово") {
    setLoading(true);
    setError("");
    setStatus("");
    try {
      const result = await action();
      setStatus(success);
      return result;
    } catch (err) {
      setError(err.message);
      return null;
    } finally {
      setLoading(false);
    }
  }

  async function refreshAll() {
    await run(async () => {
      const [nextAccounts, nextCards] = await Promise.all([
        api.request("/accounts", {}, token),
        api.request("/cards", {}, token),
      ]);
      setAccounts(nextAccounts || []);
      setCards(nextCards || []);
    }, "Данные обновлены");
  }

  function saveToken(nextToken) {
    localStorage.setItem("bank_token", nextToken);
    setToken(nextToken);
  }

  function logout() {
    localStorage.removeItem("bank_token");
    setToken("");
    setAccounts([]);
    setCards([]);
    setAnalytics(null);
    setSchedule([]);
  }

  return (
    <main className="shell">
      <header className="topbar">
        <div className="brand">
          <h1>Bank System</h1>
          <span>Клиентский кабинет для банковского API</span>
        </div>
        <div className="top-actions">
          <button className="secondary" disabled={loading} onClick={() => run(async () => {
            const data = await api.request("/cbr/key-rate");
            setKeyRate(data.rate);
          }, "Ключевая ставка загружена")}>Ключевая ставка</button>
          {keyRate !== null && <span className="pill">{keyRate}%</span>}
          {token && <button className="secondary" onClick={logout}>Выйти</button>}
        </div>
      </header>

      {!token ? (
        <AuthScreen loading={loading} run={run} saveToken={saveToken} />
      ) : (
        <section className="dashboard">
          <aside className="panel">
            <h2>Действия</h2>
            <div className="tabs">
              {[
                ["accounts", "Счета"],
                ["cards", "Карты"],
                ["transfer", "Перевод"],
                ["credits", "Кредиты"],
                ["analytics", "Аналитика"],
              ].map(([id, label]) => (
                <button key={id} className={tab === id ? "active" : ""} onClick={() => setTab(id)}>
                  {label}
                </button>
              ))}
            </div>
            <button className="secondary" disabled={loading} onClick={refreshAll}>Обновить данные</button>
            <p className={error ? "status error" : "status"}>{error || status}</p>
          </aside>

          <section className="panel">
            {tab === "accounts" && <Accounts token={token} loading={loading} run={run} accounts={accounts} setAccounts={setAccounts} />}
            {tab === "cards" && <Cards token={token} loading={loading} run={run} cards={cards} setCards={setCards} accountOptions={accountOptions} />}
            {tab === "transfer" && <Transfer token={token} loading={loading} run={run} accountOptions={accountOptions} refreshAll={refreshAll} />}
            {tab === "credits" && <Credits token={token} loading={loading} run={run} accountOptions={accountOptions} schedule={schedule} setSchedule={setSchedule} refreshAll={refreshAll} />}
            {tab === "analytics" && <Analytics token={token} loading={loading} run={run} analytics={analytics} setAnalytics={setAnalytics} />}
          </section>
        </section>
      )}
    </main>
  );
}

function AuthScreen({ loading, run, saveToken }) {
  return (
    <section className="auth-grid">
      <FormPanel
        title="Регистрация"
        fields={[
          ["email", "Email", "user@example.com"],
          ["username", "Username", "user"],
          ["password", "Пароль", "password123", "password"],
        ]}
        button="Создать пользователя"
        loading={loading}
        onSubmit={(values) => run(() => api.request("/register", { method: "POST", body: JSON.stringify(values) }), "Пользователь создан")}
      />
      <FormPanel
        title="Вход"
        fields={[
          ["email", "Email", "user@example.com"],
          ["password", "Пароль", "password123", "password"],
        ]}
        button="Получить токен"
        loading={loading}
        onSubmit={(values) => run(async () => {
          const data = await api.request("/login", { method: "POST", body: JSON.stringify(values) });
          saveToken(data.token);
        }, "Вход выполнен")}
      />
    </section>
  );
}

function Accounts({ token, loading, run, accounts, setAccounts }) {
  const [predict, setPredict] = useState({});
  return (
    <>
      <div className="toolbar">
        <button disabled={loading} onClick={() => run(async () => {
          const account = await api.request("/accounts", { method: "POST" }, token);
          setAccounts([...(accounts || []), account]);
        }, "Счет создан")}>Создать счет</button>
      </div>
      <div className="cards">
        {accounts.map((account) => (
          <div className="item" key={account.id}>
            <span className="pill">{account.currency}</span>
            <strong className="code">{account.id}</strong>
            <span>{money(account.balance)}</span>
            <DepositForm token={token} loading={loading} run={run} account={account} />
            <PredictForm token={token} loading={loading} run={run} account={account} predict={predict} setPredict={setPredict} />
          </div>
        ))}
      </div>
    </>
  );
}

function DepositForm({ token, loading, run, account }) {
  const [amount, setAmount] = useState("");
  return (
    <div className="row">
      <MoneyInput value={amount} onChange={setAmount} placeholder="Сумма, руб. коп." />
      <button disabled={loading} onClick={() => run(() => api.request(`/accounts/${account.id}/deposit`, { method: "POST", body: JSON.stringify({ amount: parseMoney(amount) }) }, token), "Счет пополнен")}>Пополнить</button>
    </div>
  );
}

function PredictForm({ token, loading, run, account, predict, setPredict }) {
  const [days, setDays] = useState("30");
  return (
    <div className="row">
      <input value={days} onChange={(e) => setDays(e.target.value)} placeholder="Дней" type="number" min="1" max="365" />
      <button className="secondary" disabled={loading} onClick={() => run(async () => {
        const data = await api.request(`/accounts/${account.id}/predict?days=${Number(days)}`, {}, token);
        setPredict({ ...predict, [account.id]: data.balance });
      }, "Прогноз рассчитан")}>Прогноз</button>
      {predict[account.id] !== undefined && <span className="muted">Прогноз: {money(predict[account.id])}</span>}
    </div>
  );
}

function Cards({ token, loading, run, cards, setCards, accountOptions }) {
  const [accountId, setAccountId] = useState("");
  return (
    <>
      <div className="toolbar">
        <select value={accountId} onChange={(e) => setAccountId(e.target.value)}>
          <option value="">Выберите счет</option>
          {accountOptions.map((option) => <option key={option.value} value={option.value}>{option.label}</option>)}
        </select>
        <button disabled={loading || !accountId} onClick={() => run(async () => {
          const card = await api.request("/cards", { method: "POST", body: JSON.stringify({ account_id: accountId }) }, token);
          setCards([...(cards || []), card]);
        }, "Карта выпущена")}>Выпустить карту</button>
      </div>
      <div className="cards">
        {cards.map((card) => (
          <div className="item" key={card.id}>
            <span className="pill">Карта</span>
            <strong className="code">{card.number || card.id}</strong>
            <span>Срок: {card.expiry || "скрыт"}</span>
            {card.cvv && <span>CVV: {card.cvv}</span>}
            <CardPayment token={token} loading={loading} run={run} card={card} />
          </div>
        ))}
      </div>
    </>
  );
}

function CardPayment({ token, loading, run, card }) {
  const [amount, setAmount] = useState("");
  const [description, setDescription] = useState("");
  return (
    <div className="form">
      <MoneyInput value={amount} onChange={setAmount} placeholder="Сумма, руб. коп." />
      <input value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Описание" />
      <button disabled={loading} onClick={() => run(() => api.request(`/cards/${card.id}/pay`, { method: "POST", body: JSON.stringify({ amount: parseMoney(amount), description }) }, token), "Платеж выполнен")}>Оплатить</button>
    </div>
  );
}

function Transfer({ token, loading, run, accountOptions, refreshAll }) {
  const [fromAccountId, setFromAccountId] = useState("");
  const [toAccountId, setToAccountId] = useState("");
  const [amount, setAmount] = useState("");
  return (
    <div className="form">
      <AccountSelect label="Списать со счета" value={fromAccountId} onChange={setFromAccountId} options={accountOptions} />
      <label>
        Зачислить на счет
        <input value={toAccountId} onChange={(e) => setToAccountId(e.target.value)} placeholder="UUID счета получателя" />
      </label>
      <label>
        Сумма, рубли и копейки
        <MoneyInput value={amount} onChange={setAmount} />
      </label>
      <button disabled={loading} onClick={() => run(async () => {
        await api.request("/transfer", { method: "POST", body: JSON.stringify({ from_account_id: fromAccountId, to_account_id: toAccountId, amount: parseMoney(amount) }) }, token);
        await refreshAll();
      }, "Перевод выполнен")}>Перевести</button>
    </div>
  );
}

function Credits({ token, loading, run, accountOptions, schedule, setSchedule, refreshAll }) {
  const [accountId, setAccountId] = useState("");
  const [principal, setPrincipal] = useState("");
  const [termMonths, setTermMonths] = useState("12");
  const [creditId, setCreditId] = useState("");
  return (
    <div className="form">
      <AccountSelect label="Счет для кредита" value={accountId} onChange={setAccountId} options={accountOptions} />
      <div className="row">
        <label>Сумма, рубли и копейки<MoneyInput value={principal} onChange={setPrincipal} /></label>
        <label>Срок, месяцев<input value={termMonths} onChange={(e) => setTermMonths(e.target.value)} type="number" min="1" /></label>
      </div>
      <button disabled={loading || !accountId} onClick={() => run(async () => {
        const data = await api.request("/credits", { method: "POST", body: JSON.stringify({ account_id: accountId, principal: parseMoney(principal), term_months: Number(termMonths) }) }, token);
        setCreditId(data.credit.id);
        setSchedule(data.schedule || []);
        await refreshAll();
      }, "Кредит оформлен")}>Оформить кредит</button>
      <label>
        ID кредита
        <input value={creditId} onChange={(e) => setCreditId(e.target.value)} placeholder="UUID кредита" />
      </label>
      <button className="secondary" disabled={loading || !creditId} onClick={() => run(async () => {
        const data = await api.request(`/credits/${creditId}/schedule`, {}, token);
        setSchedule(data || []);
      }, "График загружен")}>Показать график</button>
      <button disabled={loading || !creditId} onClick={() => run(async () => {
        await api.request(`/credits/${creditId}/payments`, { method: "POST" }, token);
        const data = await api.request(`/credits/${creditId}/schedule`, {}, token);
        setSchedule(data || []);
        await refreshAll();
      }, "Ближайший платеж погашен")}>Погасить ближайший платеж</button>
      <div className="cards">
        {schedule.map((item) => (
          <div className="item" key={item.id}>
            <strong>Платеж {item.payment_no}</strong>
            <span>{money(item.amount)} | штраф {money(item.penalty || 0)}</span>
            <span className="muted">{item.status} | {String(item.due_date).slice(0, 10)}</span>
          </div>
        ))}
      </div>
    </div>
  );
}

function Analytics({ token, loading, run, analytics, setAnalytics }) {
  const [month, setMonth] = useState(new Date().toISOString().slice(0, 7));
  return (
    <div className="form">
      <label>
        Месяц
        <input value={month} onChange={(e) => setMonth(e.target.value)} type="month" />
      </label>
      <button disabled={loading} onClick={() => run(async () => {
        const data = await api.request(`/analytics?month=${month}`, {}, token);
        setAnalytics(data);
      }, "Аналитика загружена")}>Получить аналитику</button>
      {analytics && (
        <div className="cards">
          <Metric title="Доходы" value={money(analytics.income)} />
          <Metric title="Расходы" value={money(analytics.expense)} />
          <Metric title="Кредитная нагрузка" value={`${round(analytics.credit_load_percent)}%`} />
          <Metric title="Активные кредиты" value={analytics.active_credits_count} />
        </div>
      )}
    </div>
  );
}

function FormPanel({ title, fields, button, loading, onSubmit }) {
  const [values, setValues] = useState({});
  return (
    <section className="panel">
      <h2>{title}</h2>
      <div className="form">
        {fields.map(([name, label, placeholder, type = "text"]) => (
          <label key={name}>
            {label}
            <input type={type} value={values[name] || ""} placeholder={placeholder} onChange={(e) => setValues({ ...values, [name]: e.target.value })} />
          </label>
        ))}
        <button disabled={loading} onClick={() => onSubmit(values)}>{button}</button>
      </div>
    </section>
  );
}

function AccountSelect({ label, value, onChange, options }) {
  return (
    <label>
      {label}
      <select value={value} onChange={(e) => onChange(e.target.value)}>
        <option value="">Выберите счет</option>
        {options.map((option) => <option key={option.value} value={option.value}>{option.label}</option>)}
      </select>
    </label>
  );
}

function MoneyInput({ value, onChange, placeholder = "Например: 1500,50" }) {
  return (
    <input
      value={value}
      onChange={(e) => onChange(formatMoneyInput(e.target.value))}
      inputMode="decimal"
      pattern="^[0-9 ]+([,.][0-9]{0,2})?$"
      placeholder={placeholder}
    />
  );
}

function Metric({ title, value }) {
  return (
    <div className="item">
      <span className="muted">{title}</span>
      <strong>{value}</strong>
    </div>
  );
}

function money(value) {
  return new Intl.NumberFormat("ru-RU", { style: "currency", currency: "RUB" }).format((Number(value) || 0) / 100);
}

function parseMoney(value) {
  const normalized = String(value || "")
    .trim()
    .replace(/\s+/g, "")
    .replace(",", ".");
  if (!/^\d+(\.\d{0,2})?$/.test(normalized)) {
    throw new Error("Введите сумму в формате рублей и копеек, например 1500,50");
  }
  const [rubles, kopecks = ""] = normalized.split(".");
  return Number(rubles) * 100 + Number(kopecks.padEnd(2, "0"));
}

function formatMoneyInput(value) {
  const normalized = String(value || "")
    .replace(/[^\d,.]/g, "")
    .replace(".", ",");
  const commaIndex = normalized.indexOf(",");
  const rawRubles = (commaIndex >= 0 ? normalized.slice(0, commaIndex) : normalized).replace(/\D/g, "");
  const rawKopecks = commaIndex >= 0 ? normalized.slice(commaIndex + 1).replace(/\D/g, "").slice(0, 2) : "";
  const rubles = rawRubles.replace(/^0+(?=\d)/, "").replace(/\B(?=(\d{3})+(?!\d))/g, " ");
  if (commaIndex >= 0) {
    return `${rubles || "0"},${rawKopecks}`;
  }
  return rubles;
}

function round(value) {
  return Math.round((Number(value) || 0) * 10) / 10;
}

ReactDOM.createRoot(document.getElementById("root")).render(<App />);
