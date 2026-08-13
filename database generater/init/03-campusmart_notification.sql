USE `campusmart_notification`;
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

DROP TABLE IF EXISTS `notification`;
CREATE TABLE `notification` (
  `notificationID` bigint NOT NULL AUTO_INCREMENT,
  `senderName` varchar(255) DEFAULT NULL,
  `notification_content` varchar(255) DEFAULT NULL,
  `sendTime` datetime DEFAULT NULL,
  PRIMARY KEY (`notificationID`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci ROW_FORMAT=DYNAMIC;

SET FOREIGN_KEY_CHECKS = 1;
