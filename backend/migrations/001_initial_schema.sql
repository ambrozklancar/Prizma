CREATE TABLE IF NOT EXISTS users (
  id BIGINT NOT NULL PRIMARY KEY,
  username VARCHAR(100) NOT NULL,
  display_name VARCHAR(150) NOT NULL,
  initials VARCHAR(3) NOT NULL,
  default_currency CHAR(3) NOT NULL,
  language VARCHAR(2) NOT NULL DEFAULT 'sl',
  timezone VARCHAR(100) NOT NULL,
  is_admin BOOLEAN NOT NULL DEFAULT FALSE,
  password_hash VARCHAR(255) NOT NULL DEFAULT '',
  import_settings JSON NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY users_username_unique (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Only SHA-256 hashes of the session tokens are stored.
CREATE TABLE IF NOT EXISTS user_sessions (
  token_hash BINARY(32) NOT NULL PRIMARY KEY,
  user_id BIGINT NOT NULL,
  created_at DATETIME NOT NULL,
  expires_at DATETIME NOT NULL,
  KEY user_sessions_expires_idx (expires_at),
  CONSTRAINT user_sessions_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS shortcut_api_keys (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT NOT NULL,
  name VARCHAR(80) NOT NULL,
  key_prefix VARCHAR(16) NOT NULL,
  key_hash BINARY(32) NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY shortcut_api_keys_hash_unique (key_hash),
  KEY shortcut_api_keys_user_idx (user_id),
  CONSTRAINT shortcut_api_keys_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS accounts (
  id BIGINT NOT NULL PRIMARY KEY,
  user_id BIGINT NOT NULL,
  name VARCHAR(150) NOT NULL,
  type VARCHAR(30) NOT NULL,
  currency CHAR(3) NOT NULL,
  opening_balance DECIMAL(16,2) NOT NULL DEFAULT 0,
  tracking_from DATE NULL,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  sort_order INT NOT NULL DEFAULT 0,
  UNIQUE KEY accounts_user_name_unique (user_id, name),
  CONSTRAINT accounts_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS categories (
  id BIGINT NOT NULL PRIMARY KEY,
  user_id BIGINT NOT NULL,
  name VARCHAR(150) NOT NULL,
  type VARCHAR(30) NOT NULL,
  color CHAR(7) NOT NULL,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  sort_order INT NOT NULL DEFAULT 0,
  is_system BOOLEAN NOT NULL DEFAULT FALSE,
  UNIQUE KEY categories_user_name_unique (user_id, name),
  CONSTRAINT categories_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS assets (
  id BIGINT NOT NULL PRIMARY KEY,
  user_id BIGINT NULL,
  name VARCHAR(255) NOT NULL,
  symbol VARCHAR(40) NOT NULL DEFAULT '',
  isin VARCHAR(20) NOT NULL DEFAULT '',
  currency CHAR(3) NOT NULL,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  provider VARCHAR(120) NOT NULL DEFAULT '',
  asset_class VARCHAR(120) NOT NULL DEFAULT '',
  market VARCHAR(255) NOT NULL DEFAULT '',
  distribution_policy VARCHAR(80) NOT NULL DEFAULT '',
  expense_ratio DECIMAL(8,4) NOT NULL DEFAULT 0,
  risk_level INT NOT NULL DEFAULT 0,
  current_value DECIMAL(16,2) NOT NULL DEFAULT 0,
  current_units DECIMAL(20,8) NOT NULL DEFAULT 0,
  average_buy_in DECIMAL(16,4) NOT NULL DEFAULT 0,
  valuation_date DATE NULL,
  valuation_source VARCHAR(120) NOT NULL DEFAULT '',
  catalog_only BOOLEAN NOT NULL DEFAULT FALSE,
  UNIQUE KEY assets_user_name_unique (user_id, name),
  CONSTRAINT assets_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS recurring_transactions (
  id BIGINT NOT NULL PRIMARY KEY,
  user_id BIGINT NOT NULL,
  name VARCHAR(255) NOT NULL,
  type VARCHAR(30) NOT NULL,
  amount DECIMAL(16,2) NOT NULL,
  day_of_month TINYINT NOT NULL,
  category_name VARCHAR(150) NOT NULL DEFAULT '',
  account_name VARCHAR(150) NOT NULL DEFAULT '',
  active BOOLEAN NOT NULL DEFAULT TRUE,
  start_month CHAR(7) NOT NULL,
  end_month CHAR(7) NULL,
  last_generated_month CHAR(7) NULL,
  investment_source VARCHAR(50) NOT NULL DEFAULT '',
  asset_name VARCHAR(255) NOT NULL DEFAULT '',
  from_account_name VARCHAR(150) NOT NULL DEFAULT '',
  to_account_name VARCHAR(150) NOT NULL DEFAULT '',
  CONSTRAINT recurring_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS transactions (
  id BIGINT NOT NULL PRIMARY KEY,
  user_id BIGINT NOT NULL,
  external_id VARCHAR(255) NOT NULL DEFAULT '',
  transaction_date DATE NOT NULL,
  type VARCHAR(30) NOT NULL,
  category_name VARCHAR(150) NOT NULL DEFAULT '',
  account_name VARCHAR(150) NOT NULL DEFAULT '',
  from_account_name VARCHAR(150) NOT NULL DEFAULT '',
  to_account_name VARCHAR(150) NOT NULL DEFAULT '',
  investment_source VARCHAR(50) NOT NULL DEFAULT '',
  asset_name VARCHAR(255) NOT NULL DEFAULT '',
  asset_isin VARCHAR(20) NOT NULL DEFAULT '',
  asset_class VARCHAR(120) NOT NULL DEFAULT '',
  quantity DECIMAL(20,8) NOT NULL DEFAULT 0,
  unit_price DECIMAL(16,4) NOT NULL DEFAULT 0,
  fee DECIMAL(16,2) NOT NULL DEFAULT 0,
  note TEXT NOT NULL,
  amount DECIMAL(16,2) NOT NULL,
  currency CHAR(3) NOT NULL,
  source VARCHAR(50) NOT NULL,
  recurring_id BIGINT NULL,
  shared_expense BOOLEAN NOT NULL DEFAULT FALSE,
  reimbursement_amount DECIMAL(16,2) NOT NULL DEFAULT 0,
  reimbursement_account_name VARCHAR(150) NOT NULL DEFAULT '',
  category_splits JSON NULL,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  KEY transactions_user_date_idx (user_id, transaction_date),
  KEY transactions_user_external_idx (user_id, external_id),
  KEY transactions_recurring_idx (recurring_id),
  CONSTRAINT transactions_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT transactions_recurring_fk FOREIGN KEY (recurring_id) REFERENCES recurring_transactions(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS debt_entries (
  id BIGINT NOT NULL PRIMARY KEY,
  user_id BIGINT NOT NULL,
  person_name VARCHAR(150) NOT NULL,
  amount DECIMAL(16,2) NOT NULL,
  note TEXT NOT NULL,
  entry_date DATE NOT NULL,
  currency CHAR(3) NOT NULL DEFAULT 'EUR',
  created_at DATETIME NOT NULL,
  KEY debt_entries_user_person_idx (user_id, person_name),
  CONSTRAINT debt_entries_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS account_reconciliations (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  account_id BIGINT NOT NULL,
  balance DECIMAL(16,2) NOT NULL,
  reconciled_on DATE NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY reconciliations_account_date_idx (account_id, reconciled_on),
  CONSTRAINT reconciliations_account_fk FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS fuel_prices (
  id BIGINT NOT NULL PRIMARY KEY,
  price_date DATE NOT NULL,
  petrol_95 DECIMAL(8,3) NOT NULL DEFAULT 0,
  diesel DECIMAL(8,3) NOT NULL DEFAULT 0,
  source VARCHAR(120) NOT NULL,
  UNIQUE KEY fuel_prices_date_unique (price_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- GOV.SI prices are shared in fuel_prices.  User-entered prices are kept in a
-- separate table so a personal override can never be exposed to another user.
CREATE TABLE IF NOT EXISTS manual_fuel_prices (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT NOT NULL,
  price_date DATE NOT NULL,
  petrol_95 DECIMAL(8,3) NOT NULL DEFAULT 0,
  diesel DECIMAL(8,3) NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY manual_fuel_prices_user_date_unique (user_id, price_date),
  CONSTRAINT manual_fuel_prices_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS imports (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT NOT NULL,
  source VARCHAR(50) NOT NULL,
  file_hash CHAR(64) NOT NULL,
  imported_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY imports_user_hash_unique (user_id, file_hash),
  CONSTRAINT imports_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS bank_documents (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT NOT NULL,
  source VARCHAR(20) NOT NULL,
  file_hash CHAR(64) NOT NULL,
  original_name VARCHAR(255) NOT NULL,
  storage_path VARCHAR(1024) NOT NULL,
  imported_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY bank_documents_user_hash_unique (user_id, file_hash),
  CONSTRAINT bank_documents_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS schema_metadata (
  metadata_key VARCHAR(100) NOT NULL PRIMARY KEY,
  metadata_value VARCHAR(255) NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
