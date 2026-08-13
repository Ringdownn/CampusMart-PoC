namespace go common

struct Empty {}

struct PageReq {
    1: required i64 current
    2: required i64 size
}

struct UserBrief {
    1: i64 userID (go.tag = 'json:"userID"')
    2: string nickname (go.tag = 'json:"nickname"')
    3: string avatarURL (go.tag = 'json:"avatarURL"')
    4: string username (go.tag = 'json:"username"')
}

struct User {
    1: i64 userID (go.tag = 'json:"userID"')
    2: string username (go.tag = 'json:"username"')
    3: string password (go.tag = 'json:"password"')
    4: string nickname (go.tag = 'json:"nickname"')
    5: string email (go.tag = 'json:"email"')
    6: i64 phone (go.tag = 'json:"phone"')
    7: string profileSignature (go.tag = 'json:"profileSignature"')
    8: string schoolName (go.tag = 'json:"schoolName"')
    9: i64 studentID (go.tag = 'json:"studentID"')
    10: string avatarURL (go.tag = 'json:"avatarURL"')
}

struct Goods {
    1: i64 goodID (go.tag = 'json:"goodID"')
    2: i64 publishUserID (go.tag = 'json:"publishUserID"')
    3: string title (go.tag = 'json:"title"')
    4: string appearance (go.tag = 'json:"appearance"')
    5: string itemDescription (go.tag = 'json:"itemDescription"')
    6: i64 price (go.tag = 'json:"price"')
    7: string publishTime (go.tag = 'json:"publishTime"')
}

struct GoodsVo {
    1: string pictureURL (go.tag = 'json:"pictureURL"')
    2: i64 goodID (go.tag = 'json:"goodID"')
    3: i64 publishUserID (go.tag = 'json:"publishUserID"')
    4: string avatarURL (go.tag = 'json:"avatarURL"')
    5: string nickname (go.tag = 'json:"nickname"')
    6: string title (go.tag = 'json:"title"')
    7: string appearance (go.tag = 'json:"appearance"')
    8: string itemDescription (go.tag = 'json:"itemDescription"')
    9: i64 price (go.tag = 'json:"price"')
}

struct GoodsPage {
    1: list<GoodsVo> records (go.tag = 'json:"records"')
    2: i64 total (go.tag = 'json:"total"')
    3: i64 size (go.tag = 'json:"size"')
    4: i64 current (go.tag = 'json:"current"')
    5: i64 pages (go.tag = 'json:"pages"')
}

struct Picture {
    1: i64 pictureID (go.tag = 'json:"pictureID"')
    2: string pictureURL (go.tag = 'json:"pictureURL"')
    3: i64 goodID (go.tag = 'json:"goodID"')
    4: i64 userID (go.tag = 'json:"userID"')
}

struct Notification {
    1: i64 notificationID (go.tag = 'json:"notificationID"')
    2: string senderName (go.tag = 'json:"senderName"')
    3: string notificationContent (go.tag = 'json:"notificationContent"')
    4: string sendTime (go.tag = 'json:"sendTime"')
}

struct NotificationPage {
    1: list<Notification> records (go.tag = 'json:"records"')
    2: i64 total (go.tag = 'json:"total"')
    3: i64 size (go.tag = 'json:"size"')
    4: i64 current (go.tag = 'json:"current"')
    5: i64 pages (go.tag = 'json:"pages"')
}

struct LikeResultVo {
    1: bool success (go.tag = 'json:"success"')
    2: i32 likeCount (go.tag = 'json:"likeCount"')
    3: bool isLiked (go.tag = 'json:"isLiked"')
}

struct CollectionResultVo {
    1: bool success (go.tag = 'json:"success"')
    2: i32 collectionCount (go.tag = 'json:"collectionCount"')
    3: bool isCollected (go.tag = 'json:"isCollected"')
}

// Message is the raw message row / websocket frame payload. sendTime uses the
// "2006-01-02T15:04:05.000" layout the websocket clients already send.
struct Message {
    1: i64 messageID (go.tag = 'json:"messageID"')
    2: i64 senderID (go.tag = 'json:"senderID"')
    3: i64 receiverID (go.tag = 'json:"receiverID"')
    4: i64 goodID (go.tag = 'json:"goodID"')
    5: string messageContent (go.tag = 'json:"messageContent"')
    6: string sendTime (go.tag = 'json:"sendTime"')
}

// MessageVo mirrors the Android com.example.campusmart.vo.MessageVo contract.
// sendTime is a unix millisecond timestamp, not a formatted string.
struct MessageVo {
    1: i64 messageID (go.tag = 'json:"messageID"')
    2: i64 senderID (go.tag = 'json:"senderID"')
    3: string senderNickname (go.tag = 'json:"senderNickname"')
    4: string senderAvatarURL (go.tag = 'json:"senderAvatarURL"')
    5: i64 receiverID (go.tag = 'json:"receiverID"')
    6: string receiverNickname (go.tag = 'json:"receiverNickname"')
    7: string receiverAvatarURL (go.tag = 'json:"receiverAvatarURL"')
    8: string messageContent (go.tag = 'json:"messageContent"')
    9: i64 sendTime (go.tag = 'json:"sendTime"')
    10: i64 goodID (go.tag = 'json:"goodID"')
}

// RecentChatVo keeps the historical `lastest*` misspellings and the string
// otherID that the Android client already parses.
struct RecentChatVo {
    1: string otherNickname (go.tag = 'json:"otherNickname"')
    2: string otherID (go.tag = 'json:"otherID"')
    3: string otherAvatarURL (go.tag = 'json:"otherAvatarURL"')
    4: string lastestMessage (go.tag = 'json:"lastestMessage"')
    5: i64 lastestMessageTime (go.tag = 'json:"lastestMessageTime"')
    6: i64 goodID (go.tag = 'json:"goodID"')
    7: string goodTitle (go.tag = 'json:"goodTitle"')
    8: string goodPictureURL (go.tag = 'json:"goodPictureURL"')
}

struct BaseResp {
    1: i32 statusCode
    2: string statusMessage
}
