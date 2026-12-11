# Dooray Messenger API 정리본

원본 Markdown 스펙을 문서형으로 재정리하고, 엔드포인트별 포맷을 `Method / Path / 설명 / Request / Response / HTTP Status`로 통일한 문서입니다.

## 목차

- [기본 정보](#기본-정보)
- [Messenger > Channels](#messenger->-channels)
- [Reservation > ResourcesCategory](#reservation->-resourcescategory)

## 기본 정보

기본 정보는 원문에서 확인할 수 있으며, 이 문서는 엔드포인트 중심으로 재구성되었습니다.

## Messenger > Channels

### POST /messenger/v1/channels/direct-send

- **Method**: `POST`
- **Path**: `/messenger/v1/channels/direct-send`
- **설명**: 1:1 메시지를 전송

#### Request

- Body
    

```
{    "text": "Hello World!!",    "organizationMemberId": "1"}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": {        "id": 4006824347670772680 // log-id    }}
```

- id(log-id): 메세지 id

#### HTTP Status

- 원문에 별도 명시 없음

### GET /messenger/v1/channels

- **Method**: `GET`
- **Path**: `/messenger/v1/channels`
- **설명**: 속한 대화방 목록 조회

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "totalCount": 2,    "result": [{        "id": "2138186748229007787",        "title": "",        "organization": {            "id": "2131218346506734372"        },        "type": "direct",               /* direct(1:1), private(일반 채널), me(나와의 대화), bot(봇이 만든 채널) */        "users": {            "participants": [           /* 대화방 멤버 아이디 리스트 */                {                    "type": "member",                    "member": {                        "organizationMemberId": "2138167606271073201"                    },                },                {                    "type": "member",                    "member": {                        "organizationMemberId": "1136202552584980936"                    }                }            ]        },        "me": {            "type": "member",            "member": {                "organizationMemberId": "2138167606271073201"            },            "role": "member",           /* member, creator, admin */        },        "capacity": 2,                  /* 대화방 참여가능 인원 */        "status": "normal",             /* 대화방 상태 system, normal, archived, deleted */        "createdAt": "2020-08-16T12:30:00+09:00",        "updatedAt": "2020-08-25T12:30:00+09:00",        "displayed": true,              /* 숨기기 여부 */        "role": "member",               /* member, creator, admin */        "archivedAt": null    }]}
```

#### HTTP Status

- 200
- 401
- 403
- 500

### POST /messenger/v1/channels?idType={email|member-id}

- **Method**: `POST`
- **Path**: `/messenger/v1/channels?idType={email|member-id}`
- **설명**: 대화방 생성 (direct | private) 대화방이 이미 있을경우 `CHANNEL_ALREADY_EXISTS_ERROR(-300101)` 에러를 반환

#### Request

- Body
    

```
{    "type":"private",    "capacity":"100",    "memberIds":["20000000000000"],    "title": "Title"}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": {        "id": "2790449730960545466"    }}
```

#### HTTP Status

- 200
- 401
- 403
- 500

### POST /messenger/v1/channels/{channel-id}/members/join

- **Method**: `POST`
- **Path**: `/messenger/v1/channels/{channel-id}/members/join`
- **설명**: 대화방 멤버 조인

#### Request

- Body
    

```
{    "memberIds":["2131762672128832968"]}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403
- 500

### POST /messenger/v1/channels/{channel-id}/members/leave

- **Method**: `POST`
- **Path**: `/messenger/v1/channels/{channel-id}/members/leave`
- **설명**: 대화방 멤버 제거

#### Request

- Body
    

```
{    "memberIds":["2131762672128832968"]}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403
- 500

### POST /messenger/v1/channels/{channel-id}/logs

- **Method**: `POST`
- **Path**: `/messenger/v1/channels/{channel-id}/logs`
- **설명**: 대화방에 메시지 전송 `{channelId}` 부분에 `POST /messenger/v1/channels/{channel-id}/threads/create-and-send` API 응답의 `$.result.threadChannelId` 값을 넣어 요청할 수 있습니다. `$.result.threadChannelId`에 해당하는 쓰레드에 메시지를 보냅니다.

#### Request

- Body
    

```
{    "text": "hi"}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": {        "id": "3986497071236383013",           // log-id        "channelId": "3986497069711082184"    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### GET /messenger/v1/channels/{channel-id}/logs (문서 외, 실측)

공식 문서에 없는 엔드포인트다. 2026-12-11에 개인 토큰으로 실제 호출해 확인했다(채널 30개, direct·private). 공식 보증이 없으므로 동작이 바뀔 수 있다.

- **Method**: `GET`
- **Path**: `/messenger/v1/channels/{channel-id}/logs` — `{channel-id}`는 채널 목록의 채널 id 또는 메시지의 `thread.channelId`(스레드 채널은 채널 목록에 없지만 같은 경로로 읽힌다)
- **설명**: 대화방의 메시지를 조회한다. 기본은 가장 최근 메시지부터 `seq` 내림차순이다.

#### Request

- Query
    - `size`: 한 번에 받을 건수. 생략·0 이하는 50, 1000을 넘으면 1000으로 잘린다. 숫자가 아니면 500(`SERVER_GENERAL_ERROR`).
    - `logId`: 커서가 되는 메시지 id. 그 메시지는 결과에 들지 않는다. 기본(`direction` 생략)은 그보다 **오래된** 메시지를 최신순으로 준다.
    - `direction`: `next`(대소문자 무시)면 `logId`보다 **새로운** 메시지를 오래된 순으로 준다. `logId` 없이는 효과가 없다. 그 밖의 값은 무시된다.
- 시각 기준으로 거르는 인자는 없다(`from`·`since`·`after`·`startDate`·`sentAt` 등 시각 이름과 `order`·`sort`·`limit`·`count`·`page`·`seq` 계열을 시험했으나 모두 무시된다). 시각 기준은 `sentAt`으로 클라이언트가 거른다.

#### Response

- Body
    - `header`: `isSuccessful`, `resultCode`, `resultMessage`
    - `hasMore`: 요청한 방향으로 더 있는가
    - `result[]`: `id`(문자열), `seq`(숫자), `type`, `flags`, `sender`, `sentAt`, `text`와, 있을 때만 `attachments`·`file`·`reactions`·`thread`·`originalLog`·`customName`·`customIconUrl`
- `type`: `NORMAL`·`REPLY`·`FILE`·`FORWARD`·`STICKER`·`SYSTEM`·`WEBHOOK`. `flags`: `NORMAL`·`MODIFIED`. 모든 유형에 `text`가 있다.
- `sender`: `type`(`member`), `member.organizationMemberId`. `SYSTEM`에는 `sender.type`이 없다.
- `sentAt`: ISO 8601 + 오프셋(`+09:00`) 문자열.
- `attachments[]`: `title`, `titleLink`, `text`, `color`, `description`, `imageUrl`, `onlyImageUrl`, `tagColor`, `fields[]`(`title`, `value`, `short`). 웹훅 메시지의 카드 내용이 여기에 있다.
- `file`: `id`, `fileName`, `fileSize`, `mimeType`, `title`, `memberId`, `tenantId`, `createdAt`, `updatedAt`, `expireAt`, `drmEncryptType`, `forbiddenExtensionFlag`, `imageExifRotation`, `thumbsJson`.
- `reactions[]`: `id`, `value`, `count`, `memberIds[]`.
- `thread`: `channelId`, `lastUpdatedAt`(숫자), `totalCount`(문자열).
- `originalLog`: `id` — `REPLY`·`FORWARD`의 원본 메시지.
- 멘션은 별도 칸이 없고 `text` 안의 `[@이름](dooray://<tenant-id>/members/<organizationMemberId> "member")` 꼴이다(제목은 `member`·`admin`). 채널 멘션은 `dooray://<tenant-id>/channels/<id> "channel"` 꼴이다. 내 `organizationMemberId`는 채널 목록 `result[].me.member.organizationMemberId`에 있다.
- 알 수 없는 `logId`는 HTTP 200에 `header.isSuccessful=false`, `resultCode=-300308`(`CHANNEL_LOG_NOT_EXISTS_ERROR`)와 빈 `result`로 온다. 숫자 범위를 넘는 `logId`는 HTTP 500.

#### HTTP Status

- 200
- 500

### PUT /messenger/v1/channels/{channel-id}/logs/{log-id}

- **Method**: `PUT`
- **Path**: `/messenger/v1/channels/{channel-id}/logs/{log-id}`
- **설명**: `{log-id}` 에 해당하는 메시지를 수정합니다. `{log-id}`는 아래 API 응답에서 확인할 수 있습니다. `POST /messenger/v1/channels/{channel-id}/logs` 채널(혹은 쓰레드 채널)에 메시지 전송

#### Request

```
{   "text": "update message"      // 필수(required)}
```

#### Response

```
{   "header": {      "resultCode": 0,      "resultMessage": "",      "isSuccessful": true   },   "result": null}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### DELETE /messenger/v1/channels/{channel-id}/logs/{log-id}

- **Method**: `DELETE`
- **Path**: `/messenger/v1/channels/{channel-id}/logs/{log-id}`
- **설명**: 설명 없음

#### Request

없음

#### Response

```
{   "header": {      "resultCode": 0,      "resultMessage": "",      "isSuccessful": true   },   "result": null}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### POST /messenger/v1/channels/{channel-id}/logs/{log-id}/reply

- **Method**: `POST`
- **Path**: `/messenger/v1/channels/{channel-id}/logs/{log-id}/reply`
- **설명**: 대화방의 특정 메시지에 답장(reply)을 보냅니다.

#### Request

- Body
    

```
{    "text": "답장 메시지"       // 필수(required)}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": {        "id": "3986497071236383013",           // log-id        "channelId": "3986497069711082184"    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### POST /messenger/v1/channels/{channel-id}/threads/create-and-send

- **Method**: `POST`
- **Path**: `/messenger/v1/channels/{channel-id}/threads/create-and-send`
- **설명**: 대화방에 쓰레드를 가진 메시지 전송

#### Request

- Body
    

```
{  "text": "대화방에 보낼 메시지",       // 필수(required)  "threadText": "글타래에 보낼 메시지"  // 옵션(option)}
```

#### Response

- Body
    

```
{   "header": {      "resultCode": 0,      "resultMessage": "",      "isSuccessful": true   },   "result": {      "id": "3986497071236383013", // 쓰레드 채널의 log-id      "channelId": "3986497069711082184"    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### POST /messenger/v1/channels/{channel-id}/logs/{log-id}/threads/create-and-send

- **Method**: `POST`
- **Path**: `/messenger/v1/channels/{channel-id}/logs/{log-id}/threads/create-and-send`
- **설명**: 특정 메시지(log-id)를 기반으로 글타래(thread)를 생성하고 메시지를 전송합니다. `{log-id}`는 글타래를 생성할 대상 메시지의 log-id입니다.

#### Request

- Body
    

```
{    "text": "대화방에 보낼 메시지",       // 필수(required)}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": {        "id": "3986497071236383013",              // 쓰레드 메시지를 전송할  메시지의 log-id        "channelId": "3986497069711082184"    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

## Reservation > ResourcesCategory

### GET /reservation/v1/resource-categories

- **Method**: `GET`
- **Path**: `/reservation/v1/resource-categories`
- **설명**: `사용함` 상태의 자원 유형 목록을 조회합니다. 자원 유형 공간(meetingRoom)

#### Request

- parameter
    

```
    size={}             /* 기본값: 20, 최대값: 20 */
    page={}             /* 기본값: 0 */
```

#### Response

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": [        {            "id": "3464559075285364937",    /* 자원 유형 id */            "type": "meetingRoom",          /* 자원 유형 타입 (meeting, oa, mobile, vehicle) */            "name": "회의실"                  /* 자원 유형 이름 */        }    ],    "totalCount": 5}
```

#### HTTP Status

- 원문에 별도 명시 없음
