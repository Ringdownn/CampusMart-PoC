USE `campusmart_goods`;
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

DROP TABLE IF EXISTS `goods`;
CREATE TABLE `goods` (
  `goodID` bigint NOT NULL AUTO_INCREMENT,
  `publishUserID` bigint DEFAULT NULL,
  `title` varchar(255) DEFAULT NULL,
  `appearance` varchar(255) DEFAULT NULL,
  `itemDescription` text,
  `price` bigint DEFAULT NULL,
  `publishTime` datetime DEFAULT NULL,
  PRIMARY KEY (`goodID`) USING BTREE,
  KEY `idx_publish_user` (`publishUserID`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci ROW_FORMAT=DYNAMIC;

DROP TABLE IF EXISTS `picture`;
CREATE TABLE `picture` (
  `pictureID` bigint NOT NULL AUTO_INCREMENT,
  `pictureURL` varchar(255) DEFAULT NULL,
  `goodID` bigint DEFAULT NULL,
  `userID` bigint DEFAULT NULL,
  PRIMARY KEY (`pictureID`) USING BTREE,
  KEY `idx_good_id` (`goodID`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci ROW_FORMAT=DYNAMIC;

DROP TABLE IF EXISTS `goods_like`;
CREATE TABLE `goods_like` (
  `likeID` bigint NOT NULL AUTO_INCREMENT,
  `userID` bigint NOT NULL,
  `goodID` bigint NOT NULL,
  `likeTime` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`likeID`) USING BTREE,
  UNIQUE KEY `uk_user_good_like` (`userID`, `goodID`) USING BTREE,
  KEY `idx_good_id` (`goodID`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci ROW_FORMAT=DYNAMIC;

DROP TABLE IF EXISTS `goods_collection`;
CREATE TABLE `goods_collection` (
  `collectionID` bigint NOT NULL AUTO_INCREMENT,
  `userID` bigint NOT NULL,
  `goodID` bigint NOT NULL,
  `collectionTime` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`collectionID`) USING BTREE,
  UNIQUE KEY `uk_user_good_collection` (`userID`, `goodID`) USING BTREE,
  KEY `idx_good_id` (`goodID`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci ROW_FORMAT=DYNAMIC;

SET FOREIGN_KEY_CHECKS = 1;
