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
