CREATE TABLE `customers` (
  `id` varchar(255) NOT NULL,
  `customer_type` enum('INDIVIDUAL','CORPORATE') NOT NULL DEFAULT 'INDIVIDUAL',
  `tax_id` varchar(30) DEFAULT NULL,
  `office_address` text,
  `identity_number` varchar(30) NOT NULL,
  `name` varchar(255) NOT NULL,
  `phone_number` varchar(20) NOT NULL,
  `email` varchar(255) NOT NULL,
  `occupation` varchar(100) DEFAULT NULL,
  `customer_address` text,
  `pin` varchar(255) NOT NULL,
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_identity` (`identity_number`),
  UNIQUE KEY `uq_email` (`email`),
  UNIQUE KEY `uq_phone` (`phone_number`),
  UNIQUE KEY `tax_id` (`tax_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;


CREATE TABLE `accounts` (
  `id` varchar(255) NOT NULL,
  `account_number` char(15) NOT NULL,
  `customer_id` varchar(255) NOT NULL,
  `balance` bigint NOT NULL DEFAULT '0',
  `status` enum('ACTIVE','BLOCKED','INACTIVE') NOT NULL DEFAULT 'ACTIVE',
  `failed_attempts` int NOT NULL DEFAULT '0',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`account_number`),
  KEY `fk_account_customer` (`customer_id`),
  KEY `idx_status` (`status`),
  CONSTRAINT `fk_account_customer` FOREIGN KEY (`customer_id`) REFERENCES `customers` (`id`) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `transactions` (
  `id` varchar(255) NOT NULL,
  `reference_id` varchar(255) NOT NULL,
  `account_number` char(15) NOT NULL,
  `transaction_type` enum('IN','OUT') NOT NULL,
  `transaction_category` enum('DEPOSIT','WITHDRAWAL','TRANSFER','SALARY') NOT NULL,
  `amount` bigint NOT NULL,
  `destination_account_number` char(15) DEFAULT NULL,
  `total_balance` bigint NOT NULL,
  `description` varchar(255) DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_account_created` (`account_number`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
