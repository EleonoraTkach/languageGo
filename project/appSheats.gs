// CashCraft — Google Apps Script
// ВАЖНО: если адрес Cloudflare Tunnel изменился, обнови API_URL.
const API_URL = 'https://refresh-unhelpful-preschool.ngrok-free.dev';

const TOKEN_KEY = 'CASHCRAFT_TOKEN';
const LOGIN_KEY = 'CASHCRAFT_LOGIN';

// ==========================================
// МЕНЮ
// ==========================================

function onOpen() {
  SpreadsheetApp.getUi()
    .createMenu('CashCraft')
    .addItem('Войти / Регистрация', 'showLoginDialog')
    .addItem('Выйти', 'logout')
    .addSeparator()
    .addItem('Мой аккаунт', 'showAccount')
    .addSeparator()
    .addItem('Отправить транзакцию', 'sendTransaction')
    .addItem('Установить бюджет', 'sendBudget')
    .addItem('Получить отчёт', 'getReport')
    .addItem('Отправить несколько транзакций', 'sendBulkTransactions')
    .addToUi();
}

// ==========================================
// ДИАЛОГ АВТОРИЗАЦИИ
// ==========================================

function showLoginDialog() {
  const html = HtmlService.createHtmlOutputFromFile('Login')
    .setWidth(400)
    .setHeight(440);

  SpreadsheetApp.getUi().showModalDialog(html, 'CashCraft — аккаунт');
}

/**
 * Единый разбор ответа API.
 * Возвращает объект JSON или понятную диагностическую ошибку.
 */
function parseApiResponse_(response, actionName) {
  const code = response.getResponseCode();
  const body = response.getContentText() || '';
  let data = {};

  if (body.trim()) {
    try {
      data = JSON.parse(body);
    } catch (error) {
      const excerpt = body.replace(/\s+/g, ' ').substring(0, 400);
      throw new Error(
        actionName + ': сервер вернул не JSON (HTTP ' + code + '). ' +
        'Ответ: ' + (excerpt || '[пустой ответ]') +
        '. Проверь API_URL и доступность API Gateway.'
      );
    }
  }

  if (code < 200 || code >= 300) {
    const message = data.error || data.message || data.detail ||
      ('HTTP ' + code + (body ? ': ' + body.substring(0, 300) : ''));
    throw new Error(actionName + ': ' + message);
  }

  return data;
}

/**
 * Извлекает токен с учётом распространённых имён поля.
 * Основное ожидаемое поле проекта — access_token.
 */
function extractAccessToken_(data) {
  if (!data || typeof data !== 'object') return '';
  return data.access_token || data.accessToken || data.token || '';
}

function saveSession_(loginValue, token) {
  if (!token) {
    throw new Error(
      'Сервер подтвердил запрос, но не вернул токен доступа. ' +
      'Проверь формат ответа /api/auth/login.'
    );
  }

  const properties = PropertiesService.getUserProperties();
  properties.setProperty(TOKEN_KEY, token);
  properties.setProperty(LOGIN_KEY, loginValue);
}

function login(loginValue, password) {
  const loginName = String(loginValue || '').trim();
  const passwordValue = String(password || '');

  if (!loginName || !passwordValue) {
    throw new Error('Введи логин и пароль.');
  }

  const response = UrlFetchApp.fetch(API_URL + '/api/auth/login', {
    method: 'post',
    contentType: 'application/json',
    payload: JSON.stringify({
      login: loginName,
      password: passwordValue
    }),
    muteHttpExceptions: true,
    followRedirects: true
  });

  const data = parseApiResponse_(response, 'Вход');
  const token = extractAccessToken_(data);

  if (!token) {
    throw new Error(
      'Вход не завершён: в ответе API нет access_token. ' +
      'Полученные поля: ' + Object.keys(data).join(', ')
    );
  }

  saveSession_(loginName, token);
  return 'Вход выполнен успешно!';
}

function register(loginValue, password, passwordRepeat) {
  const loginName = String(loginValue || '').trim();
  const passwordValue = String(password || '');
  const repeatValue = String(passwordRepeat || '');

  if (!loginName || !passwordValue || !repeatValue) {
    throw new Error('Заполни логин, пароль и подтверждение пароля.');
  }

  if (loginName.length < 3 || loginName.length > 50) {
    throw new Error('Логин должен содержать от 3 до 50 символов.');
  }

  if (passwordValue.length < 8) {
    throw new Error('Пароль должен содержать не менее 8 символов.');
  }

  if (passwordValue !== repeatValue) {
    throw new Error('Пароли не совпадают.');
  }

  const response = UrlFetchApp.fetch(API_URL + '/api/auth/register', {
    method: 'post',
    contentType: 'application/json',
    payload: JSON.stringify({
      login: loginName,
      password: passwordValue
    }),
    muteHttpExceptions: true,
    followRedirects: true
  });

  const data = parseApiResponse_(response, 'Регистрация');

  // Некоторые реализации выдают JWT сразу при регистрации.
  // Если токена нет, просим пользователя выполнить обычный вход.
  const token = extractAccessToken_(data);
  if (token) {
    saveSession_(loginName, token);
    return 'Регистрация успешна! Вы также вошли в CashCraft.';
  }

  return 'Регистрация успешна! Теперь войди, используя свой логин и пароль.';
}

function logout() {
  const properties = PropertiesService.getUserProperties();
  properties.deleteProperty(TOKEN_KEY);
  properties.deleteProperty(LOGIN_KEY);
  SpreadsheetApp.getUi().alert('Вы вышли из CashCraft.');
}

function showAccount() {
  const properties = PropertiesService.getUserProperties();
  const loginName = properties.getProperty(LOGIN_KEY);

  if (!loginName) {
    SpreadsheetApp.getUi().alert('Вы не авторизованы. Открой CashCraft → Войти / Регистрация.');
    return;
  }

  SpreadsheetApp.getUi().alert('Вы вошли в CashCraft под логином: ' + loginName);
}

// ==========================================
// ОБЩИЙ API ЗАПРОС С JWT
// ==========================================

function apiRequest(path, method, payload) {
  const properties = PropertiesService.getUserProperties();
  const token = properties.getProperty(TOKEN_KEY);

  if (!token) {
    throw new Error('Сначала войди в CashCraft через меню.');
  }

  const options = {
    method: method,
    contentType: 'application/json',
    headers: {
      Authorization: 'Bearer ' + token,
      Accept: 'application/json',
      'ngrok-skip-browser-warning': 'true'
    },
    muteHttpExceptions: true,
    followRedirects: true
  };
  if (payload !== undefined && payload !== null) {
    options.payload = JSON.stringify(payload);
  }

  const response = UrlFetchApp.fetch(API_URL + path, options);
  const code = response.getResponseCode();

  if (code === 401) {
    properties.deleteProperty(TOKEN_KEY);
    properties.deleteProperty(LOGIN_KEY);
    throw new Error('Сессия истекла или токен недействителен. Войди повторно.');
  }

  return parseApiResponse_(response, 'Запрос ' + path);
}

// ==========================================
// ОТПРАВКА ОДНОЙ ТРАНЗАКЦИИ
// ==========================================

function sendTransaction() {
  const sheet = SpreadsheetApp.getActiveSpreadsheet().getSheetByName('Transactions');
  if (!sheet) throw new Error('Лист Transactions не найден.');

  const activeRange = sheet.getActiveRange();
  if (!activeRange) throw new Error('Выбери строку с транзакцией.');

  const row = activeRange.getRow();
  if (row < 2) throw new Error('Выбери строку с транзакцией, начиная со второй.');

  const [amount, category, description, date] = sheet.getRange(row, 1, 1, 4).getValues()[0];

  if (amount === '' || amount == null || !category || !date) {
    throw new Error('Заполни сумму, категорию и дату.');
  }
  if (!Number.isFinite(Number(amount)) || Number(amount) <= 0) {
    throw new Error('Сумма должна быть положительным числом.');
  }

  const result = apiRequest('/api/transactions', 'post', {
    amount: Number(amount),
    category: String(category).trim(),
    description: String(description || ''),
    date: formatSheetDate(date)
  });

  SpreadsheetApp.getUi().alert(
    'Транзакция успешно добавлена!' +
    (result.id != null ? '\nID: ' + result.id : '')
  );
}

// ==========================================
// УСТАНОВКА БЮДЖЕТА
// ==========================================

function sendBudget() {
  const sheet = SpreadsheetApp.getActiveSpreadsheet().getSheetByName('Budgets');
  if (!sheet) throw new Error('Лист Budgets не найден.');

  const activeRange = sheet.getActiveRange();
  if (!activeRange) throw new Error('Выбери строку с бюджетом.');

  const row = activeRange.getRow();
  if (row < 2) throw new Error('Выбери строку с бюджетом, начиная со второй.');

  const [category, limit] = sheet.getRange(row, 1, 1, 2).getValues()[0];

  if (!category || limit === '' || limit == null) {
    throw new Error('Заполни категорию и лимит.');
  }
  if (!Number.isFinite(Number(limit)) || Number(limit) <= 0) {
    throw new Error('Лимит должен быть положительным числом.');
  }

  const result = apiRequest('/api/budgets', 'post', {
    category: String(category).trim(),
    limit: Number(limit)
  });

  SpreadsheetApp.getUi().alert(
    'Бюджет сохранён!\n' +
    (result.category || String(category)) + ': ' +
    (result.limit != null ? result.limit : Number(limit))
  );
}

// ==========================================
// ПОЛУЧЕНИЕ ОТЧЁТА
// ==========================================

function getReport() {
  const ui = SpreadsheetApp.getUi();

  const fromPrompt = ui.prompt('Отчёт', 'Дата начала (YYYY-MM-DD):', ui.ButtonSet.OK_CANCEL);
  if (fromPrompt.getSelectedButton() !== ui.Button.OK) return;

  const toPrompt = ui.prompt('Отчёт', 'Дата окончания (YYYY-MM-DD):', ui.ButtonSet.OK_CANCEL);
  if (toPrompt.getSelectedButton() !== ui.Button.OK) return;

  const from = fromPrompt.getResponseText().trim();
  const to = toPrompt.getResponseText().trim();

  if (!isValidISODate_(from) || !isValidISODate_(to)) {
    throw new Error('Укажи существующие даты в формате YYYY-MM-DD.');
  }
  if (from > to) throw new Error('Дата начала не может быть позже даты окончания.');

  const result = apiRequest(
    '/api/reports/summary?from=' + encodeURIComponent(from) + '&to=' + encodeURIComponent(to),
    'get'
  );

  if (!Array.isArray(result.categories)) {
    throw new Error('В ответе отчёта отсутствует массив categories. Проверь формат ответа API.');
  }

  const spreadsheet = SpreadsheetApp.getActiveSpreadsheet();
  let sheet = spreadsheet.getSheetByName('Reports');
  if (!sheet) sheet = spreadsheet.insertSheet('Reports');

  sheet.clearContents();

  const rows = [['Category', 'Budget limit', 'Spent', 'Budget usage']];
  result.categories.forEach(item => {
    rows.push([
      item.category || '',
      item.budget_limit != null ? item.budget_limit : '',
      item.spent != null ? item.spent : '',
      item.budget_usage != null ? item.budget_usage : ''
    ]);
  });

  rows.push(['', '', '', '']);
  rows.push(['Total expenses', result.total_expenses != null ? result.total_expenses : 0, '', '']);

  sheet.getRange(1, 1, rows.length, 4).setValues(rows);
  sheet.autoResizeColumns(1, 4);
  ui.alert('Отчёт успешно загружен на лист Reports.');
}

// ==========================================
// МАССОВАЯ ОТПРАВКА ТРАНЗАКЦИЙ
// ==========================================

function sendBulkTransactions() {
  const sheet = SpreadsheetApp.getActiveSpreadsheet().getSheetByName('Transactions');
  if (!sheet) throw new Error('Лист Transactions не найден.');

  const range = sheet.getActiveRange();
  if (!range) throw new Error('Выдели строки с транзакциями.');

  const startRow = range.getRow();
  const numRows = range.getNumRows();

  if (startRow < 2) throw new Error('Выбери строки с транзакциями, начиная со второй.');

  const values = sheet.getRange(startRow, 1, numRows, 4).getValues();
  const transactions = [];

  values.forEach((row, index) => {
    const [amount, category, description, date] = row;
    const sheetRow = startRow + index;

    if (amount === '' || amount == null || !category || !date) {
      throw new Error('Заполни сумму, категорию и дату в строке ' + sheetRow + '.');
    }
    if (!Number.isFinite(Number(amount)) || Number(amount) <= 0) {
      throw new Error('Некорректная сумма в строке ' + sheetRow + '.');
    }

    transactions.push({
      amount: Number(amount),
      category: String(category).trim(),
      description: String(description || ''),
      date: formatSheetDate(date)
    });
  });

  const result = apiRequest('/api/transactions/bulk', 'post', {
    workers: 3,
    transactions: transactions
  });

  if (typeof result.accepted !== 'number' || typeof result.rejected !== 'number') {
    throw new Error('Ответ bulk API не содержит accepted/rejected. Проверь контракт endpoint.');
  }

  let message = 'Массовый импорт завершён!\n\n' +
    'Принято: ' + result.accepted + '\n' +
    'Отклонено: ' + result.rejected;

  if (Array.isArray(result.errors) && result.errors.length > 0) {
    message += '\n\nОшибки:\n';
    result.errors.forEach(error => {
      message += 'Транзакция ' + (Number(error.index) + 1) +
        ': ' + (error.message || 'Неизвестная ошибка') + '\n';
    });
  }

  SpreadsheetApp.getUi().alert(message);
}

// ==========================================
// ВАЛИДАЦИЯ И ФОРМАТИРОВАНИЕ ДАТ
// ==========================================

function isValidISODate_(value) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
  const date = new Date(value + 'T00:00:00Z');
  return !isNaN(date.getTime()) && date.toISOString().slice(0, 10) === value;
}

function formatSheetDate(date) {
  if (!(date instanceof Date) || isNaN(date.getTime())) {
    throw new Error('Некорректная дата. Проверь формат ячейки в Google Sheets.');
  }

  const timezone = SpreadsheetApp.getActiveSpreadsheet().getSpreadsheetTimeZone();
  const datePart = Utilities.formatDate(date, timezone, 'yyyy-MM-dd');
  return datePart + 'T12:00:00Z';
}
