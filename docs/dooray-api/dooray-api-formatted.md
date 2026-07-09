# Dooray API 정리본

원본 Markdown 스펙을 문서형으로 재정리하고, 엔드포인트별 포맷을 `Method / Path / 설명 / Request / Response / HTTP Status`로 통일한 문서입니다.

## 목차

- [기본 정보](#기본-정보)
- [Common > Members](#common->-members)
- [Common > IncomingHooks](#common->-incominghooks)
- [Project > Category](#project->-category)
- [Project > Projects](#project->-projects)
- [Project > Projects > Workflows](#project->-projects->-workflows)
- [Project > Projects > EmailAddress](#project->-projects->-emailaddress)
- [Project > Projects > Tags](#project->-projects->-tags)
- [Project > Projects > Milestones](#project->-projects->-milestones)
- [Project > Projects > Hooks](#project->-projects->-hooks)
- [Project > Projects > Members](#project->-projects->-members)
- [Project > Projects > MemberGroups](#project->-projects->-membergroups)
- [Project > Projects > Template](#project->-projects->-template)
- [Project > Posts](#project->-posts)
- [Project > Projects > Posts](#project->-projects->-posts)
- [Project > Projects > Posts > Logs](#project->-projects->-posts->-logs)
- [Calendar > Calendars](#calendar->-calendars)
- [Calendar > Calendars > Events](#calendar->-calendars->-events)
- [Drive > Drives](#drive->-drives)
- [Drive > Files](#drive->-files)
- [Drive > Drives > Files](#drive->-drives->-files)
- [Drive > Drives > Files > SharedLinks](#drive->-drives->-files->-sharedlinks)
- [Wiki > Pages](#wiki->-pages)
- [Wiki > Pages > Comments](#wiki->-pages->-comments)
- [Wiki > Pages > SharedLinks](#wiki->-pages->-sharedlinks)
- [Wiki > Attach Files](#wiki->-attach-files)
- [Wiki > Pages > Files](#wiki->-pages->-files)
- [Wiki > Files](#wiki->-files)
- [Messenger > Channels](#messenger->-channels)
- [Reservation > ResourcesCategory](#reservation->-resourcescategory)
- [Reservation > Resources](#reservation->-resources)
- [Reservation > Resource Reservations](#reservation->-resource-reservations)
- [Contact > Contacts](#contact->-contacts)

## 기본 정보

# 기본

- 민간 클라우드
    
    - [https://api.dooray.com](https://api.dooray.com/)
        
- 공공 클라우드
    
    - [https://api.gov-dooray.com](https://api.gov-dooray.com/)
        
- 공공 업무망 클라우드
    
    - [https://api.gov-dooray.co.kr](https://api.gov-dooray.co.kr/)
        
- 금융 클라우드
    
    - [https://api.dooray.co.kr](https://api.dooray.co.kr/)
        

### 개인 API 인증 토큰 발급 과정

- 개인설정 > API > 개인 인증 토큰 메뉴에서 생성합니다.
    

### 개인 API 인증 토큰 사용 방법

- API 호출시 `Authorization` 헤더와 함께 사용합니다.
    

```
# 민간 클라우드
$ curl -H 'Authorization: dooray-api {TOKEN}' https://api.dooray.com/project/v1/projects/{project-id}

# 공공 클라우드
$ curl -H 'Authorization: dooray-api {TOKEN}' https://api.gov-dooray.com/project/v1/projects/{project-id}

# 공공 업무망 클라우드
$ curl -H 'Authorization: dooray-api {TOKEN}' https://api.gov-dooray.co.kr/project/v1/projects/{project-id}

# 금융 클라우드
$ curl -H 'Authorization: dooray-api {TOKEN}' https://api.dooray.co.kr/project/v1/projects/{project-id}
```

### 개인 API 인증 토큰 권한

- 토큰을 발급 받은 계정과 동일한 권한을 갖습니다.
    
- API 로 작업한 내용은 해당 사용자가 로그인하여 Dooray 를 직접 사용하는 것과 차이가 없습니다.
    
- ACL 도 해당 계정에 적용되는 것과 동일하게 적용됩니다. (IP ACL, User ACL)
    

보안 위험성으로 인해 TLS 1.0, TLS 1.1 버전은 더이상 지원하지 않습니다.

따라서, Dooray-API를 사용하실 때에는 TLS 1.2 이상 버전으로 요청해주셔야 정상 이용 가능합니다.

- json 포맷을 사용합니다.
    

### 요청 메시지

- 모든 요청에 'Authorization' 헤더를 포함하여 요청합니다.
    
- json body 를 포함하여 보내야 하는 메시지의 경우, `Content-Type` 헤더를 명시하여야 합니다.
    

```
    Content-Type: application/json
```

### 응답 메시지

- 응답결과 json에 스펙에 명시되지 않은 추가 필드가 응답될 수 있습니다.
    
    - 클라이언트에서는 스펙에 명시되지 않은 추가 필드는 무시합니다.
        

#### 응답 결과 해석

- HTTP Status 응답 코드와 Body 내의 `header` 블럭을 사용하여 기본 결과를 표시합니다.
    
- 사용하는 HTTP Status 응답코드는 다음과 같습니다.
    
    - 200: 성공
        
    - 301: 리소스의 위치가 다른 곳인 경우
        
    - 302: 리소스의 위치가 다른 곳인 경우
        
    - 303: 리소스의 위치가 다른 곳인 경우
        
    - 307: 리소스의 위치가 다른 곳인 경우
        
    - 400: 사용자 입력 오류
        
    - 401: 인증되지 않은 요청인 경우 (예, Authorization 헤더가 없는 경우, 토큰이 폐기된 경우, 잘못된 토큰을 보낸 경우)
        
    - 403: 권한이 없는 경우(예, 프로젝트 어드민만 할 수 있는 작업을 일반 멤버가 하는 경우)
        
    - 404: 존재하지 않는 리소스를 요청하는 경우. (예외적으로 권한이 없는 리소스의 경우에도 404가 나오는 경우가 있음)
        
    - 409: 중복되는 리소스 생성 요청의 경우
        
    - 415: Content-Type 이 맞지 않는 경우
        
    - 429: 너무 많은 요청을 보내는 경우
        
    - 500: 서버에서 작업에 실패한 경우
        
- 그 외 상세한 정보가 필요한 경우 응답 body 내의 `header.resultCode, header.resultMessage` 를 사용합니다.
    
    - `header.resultMessage` 는 사람을 위해 제공되는 필드입니다.
        
    - `header.resultMessage` 는 이해하기 쉬운 형태로 예고 없이 변경될 수 있습니다.
        
    - `header.resultMessage` 는 적절한 응답인지 확인을 위해 프로그램 로직에서 사용하는 것을 지양해야합니다.
        

### 요청 제한(Rate limiter)

- API 요청에는 요청 제한이 적용됩니다.
    
- Token Bucket 알고리즘 기반으로 동작하며, 1초마다 토큰이 보충됩니다.
    

#### 응답 헤더

API 응답에는 다음의 Rate Limit 관련 헤더가 포함됩니다.

|헤더 이름|설명|
|---|---|
|X-RateLimit-Remaining|현재 남아있는 토큰 수|
|X-RateLimit-Requested-Tokens|이번 요청에서 사용된 토큰 수|
|X-RateLimit-Burst-Capacity|최대 토큰 용량 (버스트 허용량)|
|X-RateLimit-Replenish-Rate|1초당 보충되는 토큰 수|

#### 토큰 보충

- 토큰은 1초마다 `X-RateLimit-Replenish-Rate` 값만큼 자동으로 보충됩니다.
    
- 보충된 토큰은 `X-RateLimit-Burst-Capacity` 를 초과할 수 없습니다.
    
- `X-RateLimit-Replenish-Rate` 및 `X-RateLimit-Burst-Capacity` 설정 값은 사전 고지 없이 변경될 수 있습니다.
    
    - 고정 값이 아닌 응답 헤더에서 받은 값을 사용하시기 바랍니다.
        

#### 요청 제한 초과 시

- 토큰이 부족한 경우 HTTP 429 (Too Many Requests) 응답이 반환됩니다.
    
- 429응답을 받으셨다면, 잠시 후 다시 요청해 주세요.
    

# API Spec

## Common > Members

### GET /common/v1/members

- **Method**: `GET`
- **Path**: `/common/v1/members`
- **설명**: 멤버 목록을 응답

#### Request

- Parameters
    

```
    externalEmailAddresses={},{}    /* 멤버 검색 조건: 외부 이메일, 정확히 일치해야 응답 (like 검색 아님) */
    name={}                         /* 멤버 검색 조건: 사용자 이름 */
    userCode={}                     /* 멤버 검색 조건: 사용자 ID like */
    userCodeExact={}                /* 멤버 검색 조건: 사용자 ID exact match */
    idProviderUserId={}             /* 멤버 검색 조건: SSO 연결한 경우, SSO 가 제공하는 사용자 ID  (예. 사번) */
    page={}                         /* 시작: 0, 기본값: 0 */
    size={}                         /* 기본값: 20, 최댓값: 100 */
```

##### 요청 예제

```
GET /common/v1/members?externalEmailAddresses=hongildong01@xxx.dooray.com,rabbit33@xxx.dooray.com&page=0&size=20
* 사용자의 외부 메일주소와 일치하는 멤버 목록 응답
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "{id}",                                           /* Dooray Member Id */        "name": "{name}",                                       /* 사용자 이름 */        "userCode": "",                                         /* 사용자 ID */        "externalEmailAddress": "{extenralEmailAddress}"        /* 외부 이메일 주소 */    }],    "totalCount": 1                                             /* 필터 조건에 맞는 전체 아이템 수 */}
```

#### HTTP Status

- 200
- 400 요청에 `externalEmailAddresses` (필수 필드) 정보가 없는 경우
- 401
- 403
- 500
- 404 는 없음, 조건에 해당하는 것이 없는 경우 빈 배열 응답
- `externalEmailAddresses` 는 필수 인자. 요청에 없는 경우 HTTP 응답코드 400 을 응답.

### GET /common/v1/members/{member-id}

- **Method**: `GET`
- **Path**: `/common/v1/members/{member-id}`
- **설명**: 멤버 상세 내용 응답

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",                           /* Dooray Member Id */        "idProviderType": "",               /* sso, service */        "idProviderUserId": "",        "name": "",        "userCode": "",        "externalEmailAddress": "",        "defaultOrganization": {            "id": ""        },        "locale": "",        "timezoneName": "",        "englishName": "",        "nativeName": "",        "nickname": "",        "displayMemberId": ""    }}
```

#### HTTP Status

- 200
- 400 요청에 `member-id` (필수 필드) 정보가 없는 경우
- 401 권한 에러
- 403 권한 에러
- 404 member-id에 해당하는 멤버가 없는 경우
- 500
- ``

### GET /common/v1/members/me

- **Method**: `GET`
- **Path**: `/common/v1/members/me`
- **설명**: 헤더에 입력한 개인 인증 토큰에 대한 멤버의 정보를 응답합니다.

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",                           /* Dooray Member Id */        "idProviderType": "",               /* sso, service */        "idProviderUserId": "",        "name": "",        "userCode": "",        "externalEmailAddress": "",        "defaultOrganization": {            "id": ""        },        "locale": "",        "timezoneName": "",        "englishName": "",        "nativeName": "",        "nickname": "",        "displayMemberId": ""    }}
```

#### HTTP Status

- 200 성공
- 401 개인 인증 토큰 에러
- 500 서버 에러

## Common > IncomingHooks

### POST /common/v1/incoming-hooks

- **Method**: `POST`
- **Path**: `/common/v1/incoming-hooks`
- **설명**: incoming hook 생성 요청

#### Request

- Body
    

```
{    "name": "",                         /* Dooray 화면에 표시되는 Bot 이름 */    "serviceType": "",                  /* 서비스타입 gitlab */    "projectIds": [""]                  /* project-id */}
```

- 사용가능한서비스 타입
    
    - github
        
    - jenkins
        
    - trello
        
    - newrelic
        
    - jira
        
    - bitbucket
        
    - ifttt
        
    - incoming

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",                       /* 생성된 incoming hook id */        "url": ""                       /* 생성된 incoming hook url  예) https://hook.dooray.com/services/.... */    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 500

### GET /common/v1/incoming-hooks/{incoming-hook-id}

- **Method**: `GET`
- **Path**: `/common/v1/incoming-hooks/{incoming-hook-id}`
- **설명**: incoming-hook 정보 하나를 확인

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "1",                  /* incoming hook id */        "name": "gitlab",           /* Dooray 화면에 표시되는 Bot 이름 */        "serviceType": "gitlab",    /* 서비스타입 */        "projects": [{            "id": ""        }],        "url": ""                   /* incoming hook url */    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### DELETE /common/v1/incoming-hooks/{incoming-hook-id}

- **Method**: `DELETE`
- **Path**: `/common/v1/incoming-hooks/{incoming-hook-id}`
- **설명**: 설명 없음

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

## Project > Category

### GET /project/v1/project-categories

- **Method**: `GET`
- **Path**: `/project/v1/project-categories`
- **설명**: 프로젝트 카테고리 목록 조회 프로젝트 카테고리 생성은 admin 페이지에 접속하여 추가할 수 있습니다. `admin 페이지 > 테넌트 관리 > 프로젝트 > 카테고리 관리`

#### Request

- Parameters
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": [        {            "id": "4148669017736732092",            "parentProjectCategoryId": null,            "name": "프로젝트 문의",            "order": 0        },        {            "id": "4148669060715012360",            "parentProjectCategoryId": "4148669017736732092",            "name": "CS",            "order": 0        }    ]}
```

#### HTTP Status

- 200
- 401
- 500

## Project > Projects

### POST /project/v1/projects

- **Method**: `POST`
- **Path**: `/project/v1/projects`
- **설명**: 프로젝트 생성

#### Request

- Body
    

```
{    "projectCategoryId": "{projectCategoryId}", /* Optional 프로젝트 카테고리 설정시 사용*/    "code": "",                         /* 화면에 보이는 프로젝트 명 */    "description": "",    "scope": "private"                  /* private | public */}
```

- 요청자가 속한 organization 소속으로 project 를 생성

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 409
- 500

### GET /project/v1/projects

- **Method**: `GET`
- **Path**: `/project/v1/projects`
- **설명**: 접근 가능한 프로젝트 목록

#### Request

- Parameters:
    

```
  member=me
  page={}           /* 페이지번호(0 base), Default value : 0 */
  size={}           /* 페이지사이즈: 20, 최댓값: 100 */
  type={}           /* private, public (default public) */
  scope={}          /* type이 public인경우, private, public (default private) */
  state={}          /* active,archived */
```

#### Response

```
{   "header":{      "isSuccessful":true,      "resultCode":0,      "resultMessage":"Success"   },   "result":[      {         "id":"1",         "code":"techcenter",         "description":"기술센터 업무용 프로젝트 입니다.",         "state": "",         "scope":"public",         "type" : "project", /* PUBLIC: 일반 프로젝트, PRIVATE: 개인간 프로젝트 */         "organization":{            "id":"1"         },         "drive":{            "id":"1"         },         "wiki":{            "id":"1"         },         "projectCategoryId": null  /* nullable 값이 있으면, 카테고리 있는 프로젝트 */      }   ],   "totalCount":1}
```

- Parameters
    
    - member=me
        
        - 내가 속한 프로젝트만 응답
            
    - state=active, archived
        
        - 프로젝트 상태가 active 또는 archived 인 목록요청
            
        - state 종류는 다음과 같음: active|archived|deleted
            
    - scope=private,public
        
        - 프로젝트 접근범위가 private 또는 public인 목록 요청
            
        - scope 종류는 다음과 같음: private|public
            
            - private: 프로젝트 멤버만 접근 가능한 프로젝트
                
            - public: guest가 아닌 org 멤버면 누구나 접근 가능한 프로젝트
                
                - 권한 세부 설정이 필요함
                    
        - type=private,pubilc
            
            - type=private 이 포함되면 개인 프로젝트를 응답
                
            - 개인 프로젝트가 응답에 포함되는 경우, 항상 제일 처음에 응답됨
                
            - type 조건이 명시되지 않는 경우 type=public 으로 동작

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### GET /project/v1/projects/{project-id}

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}`
- **설명**: 프로젝트 한 개의 정보를 확인

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "code": "",        "description": "",        "scope": "private",        "organizationId": "",        "projectCategoryId": null  /* nullable 값이 있으면, 카테고리 있는 프로젝트 */    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### POST /project/v1/projects/is-creatable

- **Method**: `POST`
- **Path**: `/project/v1/projects/is-creatable`
- **설명**: 프로젝트를 생성할 수 있는 지 확인합니다.

#### Request

```
{    "code": ""}
```

- 이미 존재하지 않는 프로젝트여야 합니다.
    
- 이름이 조건에 맞아야 합니다. (한중일영숫자 특수문자 일부)

#### Response

- 성공
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

- 실패

#### HTTP Status

- 200
- 400 - 조건에 맞지 않는 이름
- 401
- 403
- 404
- 409 - 이미 존재하는 이름

## Project > Projects > Workflows

### GET /project/v1/projects/{project-id}/workflows

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/workflows`
- **설명**: {project-id}에 해당하는 프로젝트의 업무 상태를 조회합니다.

#### Request

- 없음

#### Response

```
{  "header": {    "resultCode": 0,    "resultMessage": "",    "isSuccessful": true  },  "result": [    {      "id": "1",      "name": "대기",      "order": 0,                                   /* 같은 workflow class 내에서의 순서 */      "names": [        { "locale": "ko_KR", "name": "대기" },        { "locale": "en_US", "name": "대기" },        { "locale": "ja_JP", "name": "대기" },        { "locale": "zh_CN", "name": "대기" }      ],      "class": "backlog"    },    {      "id": "2",      "name": "등록",      "order": 100,      "names": [        { "locale": "en_US", "name": "To Do" },        { "locale": "ko_KR", "name": "할 일" },        { "locale": "zh_CN", "name": "要做" },        { "locale": "ja_JP", "name": "登録" }      ],      "class": "registered"    },    {      "id": "3",      "name": "진행",      "order": 200,      "names": [        { "locale": "ko_KR", "name": "진행" },        { "locale": "zh_CN", "name": "进行中" },        { "locale": "en_US", "name": "Doing" },        { "locale": "ja_JP", "name": "進行中" }      ],      "class": "working"    },    {      "id": "4",      "name": "완료",      "order": 400,      "names": [        { "locale": "ko_KR", "name": "완료" },        { "locale": "zh_CN", "name": "完成" },        { "locale": "en_US", "name": "Done" },        { "locale": "ja_JP", "name": "完了" }      ],      "class": "closed"    }  ],  "totalCount": 4}
```

- workflow class 종류
    
    - backlog: 대기
        
    - registered: 등록 (= 할 일)
        
    - working: 진행 중
        
    - closed: 완료
        
- 구현 유의사항
    
    - project-api 응답에선 projectId 가 포함되어 있습니다.
        
    - projectId 가 응답에 나가지 않도록 해주세요.

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### POST /project/v1/projects/{project-id}/workflows

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/workflows`
- **설명**: 업무 상태를 추가합니다.

#### Request

```
{    "name": "완료",                              // 업무 상태 이름    "order": 400,                                // 정렬 순서    "names": [                                   // 다국어 설정        { "locale": "ko_KR", "name": "완료" },        { "locale": "zh_CN", "name": "完成" },        { "locale": "en_US", "name": "Done" },        { "locale": "ja_JP", "name": "完了" }    ],    "class": "closed"                            // 업무 상태 class - backlog: 대기, registered: 등록 (= 할 일), working: 진행 중, closed: 완료}
```

#### Response

```
{  "header": {    "resultCode": 0,    "resultMessage": "",    "isSuccessful": true  },  "result": null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### PUT /project/v1/projects/{project-id}/workflows/{workflow-id}

- **Method**: `PUT`
- **Path**: `/project/v1/projects/{project-id}/workflows/{workflow-id}`
- **설명**: 업무 상태를 수정합니다.

#### Request

```
{    "name": "완료",                              // 업무 상태 이름    "order": 400,                                // 정렬 순서    "names": [                                   // 다국어 설정        { "locale": "ko_KR", "name": "완료" },        { "locale": "zh_CN", "name": "完成" },        { "locale": "en_US", "name": "Done" },        { "locale": "ja_JP", "name": "完了" }    ],    "class": "closed"                            // 업무 상태 class - backlog: 대기, registered: 등록 (= 할 일), working: 진행 중, closed: 완료}
```

#### Response

```
{  "header": {    "resultCode": 0,    "resultMessage": "",    "isSuccessful": true  },  "result": null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### POST /project/v1/projects/{project-id}/workflows/{workflow-id}/delete

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/workflows/{workflow-id}/delete`
- **설명**: 업무 상태를 삭제합니다.

#### Request

```
{    "toBeWorkflowId": "3629707640373969653"}
```

- 삭제될 상태로 설정된 업무의 상태를 toBeWorkflowId로 변경합니다.

#### Response

```
{  "header": {    "resultCode": 0,    "resultMessage": "",    "isSuccessful": true  },  "result": null}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

## Project > Projects > EmailAddress

### POST /project/v1/projects/{project-id}/email-addresses

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/email-addresses`
- **설명**: 프로젝트 하위에 이메일 생성

#### Request

- Body
    

```
{    "emailAddress": "",    "name": ""}
```

- emailAddress
    
    - 해당 프로젝트에서 앞으로 수신에 사용할 메일 주소이므로 다음의 제약을 지켜서 생성 요청 해야 함
        
        - 도메인 파트는 해당 테넌트에서 메일 수신 도메인으로 사용할 수 있는 것을 사용해야 함
            
            - `{domain}.dooray.com` 혹은 별도 등록한 사용자 메일 도메인
                
        - 로컬 파트는 해당 테넌트에서 다른 곳(아래)에서 현재까지 사용되지 않는 것이어야 함
            
            - 사용자 메일 주소 (alias 포함)
                
            - 다른 프로젝트의 메일주소
                
            - 메신저 대화방에 부여된 메일 주소
                
            - DL 에 부여된 메일 주소
                
    - 제약사항에 위배되는 경우 HTTP 응답코드 `400` 응답을 함

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 409
- 500

### GET /project/v1/projects/{project-id}/email-addresses/{email-address-id}

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/email-addresses/{email-address-id}`
- **설명**: 프로젝트 메일 정보 확인

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "emailAddress": "",        "name": ""    }}
```

#### HTTP Status

- 원문에 별도 명시 없음

## Project > Projects > Tags

### POST /project/v1/projects/{project-id}/tags

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/tags`
- **설명**: 프로젝트에 태그 생성

#### Request

- Body
    

```
{    "name": "",    "color": "ffffff"}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 409
- 500
- ### 참고
- 태그 생성
- {group name}:{tag name}
- group name 선택사항
- group name 이 없으면 개별 태그 생성
- #### 개별 태그
- Request Body
- {    "name": "myTag",    "color": "ffffff"}
- #### 그룹 태그
- {    "name": "myGroup:myTag1",    "color": "ffffff"}
- {    "name": "myGroup:myTag2",    "color": "ffffff"}

### GET /project/v1/projects/{project-id}/tags

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/tags`
- **설명**: 설명 없음

#### Request

- Parameters
    

```
    page={}       /* 기본값 0 */
    size={}       /* 기본값: 20, 최댓값: 100 */
```

#### Response

- Body
    

```
{
    "header": {
        "resultCode": 0,
        "resultMessage": "",
        "isSuccessful": true
    },
    "result": [{
        "id": "1",
        "name": "Q1가입경로: 기타",
        "color": "c6eab3",
        "tagGroup": {
            "id": "",
            "name": "",
            "mandatory": true,
            "selectOne": false
        }
    },{
        "id": "2",
        "name": " 본사권유",
        "color": "c6eab3",
        "tagGroup": null
    }],
    "totalCount": 2
}
```

#### HTTP Status

- 200
- 400
- 401
- 404
- 500
- tagGroup
- mandatory
- true인 경우
- 업무등록시 해당 tag group에서 하나이상의 tag가 할당 되어야 함
- selectOne
- 업무등록시 해당 그룹에서 하나의 tag를 할당 되어야 함
- false인 경우
- 업무등록시 해당 그룹에서 하나 이상의 tag를 할당 되어야 함

### GET /project/v1/projects/{project-id}/tags/{tag-id}

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/tags/{tag-id}`
- **설명**: 프로젝트 태그 정보 확인

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "name": "",        "color": "ffffff",        "tagGroup": {            "id": "",            "name": "",            "mandatory": true,            "selectOne": false        }    }}
```

#### HTTP Status

- 200
- 400
- 401
- 404
- 500

### PUT /project/v1/projects/{project-id}/tag-groups/{id}

- **Method**: `PUT`
- **Path**: `/project/v1/projects/{project-id}/tag-groups/{id}`
- **설명**: 태그 그룹 수정

#### Request

```
{
    "mandatory": true,                  /* 해당 tag 그룹 내의 태그를 필수 태그로 지정 */
    "selectOne": false                  /* 해당 tag 그룹 내의 태그는 하나만 선택 가능 */
}
```

#### Response

```
{
    "header": {
        "isSuccessful": true,
        "resultCode": 0,
        "resultMessage": ""
    },
    "result": null
}
```

#### HTTP Status

- 원문에 별도 명시 없음

## Project > Projects > Milestones

### POST /project/v1/projects/{project-id}/milestones

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/milestones`
- **설명**: 단계 생성

#### Request

```
{    "name":"단계 1단계",    "startedAt":"2015-06-22+09:00",    "endedAt":"2015-08-22+09:00"}
```

#### Response

```
{    "header":{        "isSuccessful":true,        "resultCode":0,        "resultMessage":""    },    "result":{        "id":""    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### GET /project/v1/projects/{project-id}/milestones

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/milestones`
- **설명**: 프로젝트 단계 목록 확인

#### Request

- Parameters
    

```
    page={}             /* 기본값: 0 */
    size={}             /* 기본값: 20, 최댓값: 100 */
    status={}           /* open | closed */
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "1",        "name": "단계 1단계",        "status": "open",                             /* open, closed */        "startedAt": "2019-06-20+09:00",        "endedAt": "2019-08-25+09:00",        "closedAt": null,        "createdAt": "2019-06-20T11:30:00+09:00",        "updatedAt": "2019-08-20T11:30:00+09:00",    }],    "totalCount": "1"}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404 project-id 가 존재하지 않는 경우
- 500

### GET /project/v1/projects/{project-id}/milestones/{milestone-id}

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/milestones/{milestone-id}`
- **설명**: 단계 상세 조회

#### Request

- 없음

#### Response

```
{    "header":{        "isSuccessful":true,        "resultCode":0,        "resultMessage":""    },    "result":{        "id":"1",        "name":"단계 1단계",        "status":"open",        "startedAt":"2015-06-20+09:00",        "endedAt":"2015-08-25+09:00",        "closedAt":null,        "createdAt":"2015-06-20T11:30:00+09:00",        "updatedAt":"2015-08-20T11:30:00+09:00"    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### PUT /project/v1/projects/{project-id}/milestones/{milestone-id}

- **Method**: `PUT`
- **Path**: `/project/v1/projects/{project-id}/milestones/{milestone-id}`
- **설명**: 단계 수정

#### Request

```
{    "name":"단계 2단계",    "status":"closed",    "startedAt":"2015-07-22+09:00",    "endedAt":"2015-08-22+09:00"}
```

#### Response

```
{    "header":{        "isSuccessful":true,        "resultCode":0,        "resultMessage":""    },    "result":null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### DELETE /project/v1/projects/{project-id}/milestones/{milestone-id}

- **Method**: `DELETE`
- **Path**: `/project/v1/projects/{project-id}/milestones/{milestone-id}`
- **설명**: 단계 삭제

#### Request

- 없음

#### Response

```
{    "header":{        "isSuccessful":true,        "resultCode":0,        "resultMessage":""    },    "result":null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

## Project > Projects > Hooks

### POST /project/v1/projects/{project-id}/hooks

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/hooks`
- **설명**: 프로젝트 Hook 생성

#### Request

- Body
    

```
{    "url": "",    "type": "task",              /* task | project (default: task)*/    "sendEvents": [ "postCreated", "postCommentCreated", "postTagChanged", "postDueDateChanged", "postWorkflowChanged" ],    "option": { // Optional.  postCreated, postBodyChanged, postCommentCreated, postCommentUpdated event 에 사용가능        "body" : {            "include": false,            "embedInlineImage": false        }    }}
```

- `type` 에 따라 sendEvents 설정할 수 있는 event가 다름
    
    - task - postCreated, postTagChanged, postWorkflowChanged, postDueDateChanged, postCommentCreated, postSubjectChanged, postBodyChanged, postUserChanged, postMilestoneChanged, postCommentCreated, postParentChanged, postMoved
        
    - project - stateChanged, codeChanged, memberChanged
        
- `sendEvents` 에는 필요한 이벤트를 등록
    
    - 1개 url 이 여러 이벤트를 모두 받는 것이 가능.
        
- option은 postCreated, postBodyChanged, postCommentCreated, postCommentUpdated 이벤트에 사용 가능
    
    - body.include - true시 hook request body에 body 내용을 포함
        
    - body.embedInlineImage - true시 인라인 이미지 url을 base64 이미지 형태로 변경 응답

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 500

## Project > Projects > Members

### POST /project/v1/projects/{project-id}/members

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/members`
- **설명**: 프로젝트에 멤버 추가

#### Request

- Body
    

```
{    "organizationMemberId": "",    "role": "member"                                /* admin | member */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 409
- 500

### GET /project/v1/projects/{project-id}/members

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/members`
- **설명**: 프로젝트 멤버 확인

#### Request

- Parameters
    

```
    page={}                         /* 기본값: 0 */
    size={}                         /* 기본값: 20, 최댓값: 100 */
    roles={project-role-list}       /* admin, member, 디폴트 모두 조회 */
```

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "organizationMemberId": "1",        "role": "admin"             /* admin | member */    }],    "totalCount": "1"}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### GET /project/v1/projects/{project-id}/members/{member-id}

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/members/{member-id}`
- **설명**: 프로젝트 멤버 확인

#### Request

- 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "organizationMemberId": "1",        "role": "admin"             /* admin | member | postuser | leaver */    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

## Project > Projects > MemberGroups

### GET /project/v1/projects/{project-id}/member-groups

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/member-groups`
- **설명**: 프로젝트 멤버그룹목록 확인

#### Request

```
    page={}         /* 기본값: 0 */
    size={}         /* 기본값: 20, 최댓값: 100 */
```

#### Response

```
{   "header":{      "isSuccessful":true,      "resultCode":0,      "resultMessage":""   },   "result":[      {         "id":"1",         "code":"mygroup",         "project":{            "id":"100",            "code": "project-code"         },         "createdAt":"2021-11-25T15:09:31+09:00",         "updatedAt":"2021-11-25T15:09:31+09:00"      }   ]}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### GET /project/v1/projects/{project-id}/member-groups/{member-group-id}

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/member-groups/{member-group-id}`
- **설명**: 프로젝트 멤버그룹 확인

#### Request

*없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "1",        "code": "mygroup",        "project": {            "id": "100",            "code": "project-code"        },        "createdAt": "2021-11-25T15:09:31+09:00",        "updatedAt": "2021-11-25T15:09:31+09:00",        "members": [            {                "organizationMember": {                    "id": "1000",                    "name": ""                }            }        ]    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

## Project > Projects > Template

### POST /project/v1/projects/{project-id}/templates

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/templates`
- **설명**: 프로젝트에 업무 템플릿 등록

#### Request

- Body
    

```
{    "templateName": "요건 등록",                /* 필수 필드 */    "users": {        "to": [{            "type": "member",            "member": {                "organizationMemberId": "1"            }        }, {            "type": "member",            "member": {                "organizationMemberId": "2"            }        }, {            "type": "emailUser",            "emailUser": {                "emailAddress": "",                "name": ""            }        }],        "cc": []    },    "body": {        "mimeType": "text/x-markdown",          /* text/html text/x-markdown */        "content": ""    },    "guide": {                                  /* 템플릿 쓰기 창에서 사용자에게 보여주는 가이드 내용 */        "mimeType": "text/x-markdown",          /* text/html text/x-markdown */        "content": ""    },    "subject": "템플릿 테스트",    "dueDate": "2019-09-25T23:59:00+09:00",    "dueDateFlag": true,    "milestoneId": "1",                         /* 프로젝트에 속한 단계 중 선택, 단계ID */    "tagIds": ["1"],                            /* 프로젝트에 속한 Tag 중 선택, TagID 목록 */    "priority": "none",                         /* hightest, high, normal, low, lowest, none */    "isDefault": false                          /* 템플릿을 해당 프로젝트의 기본 템플릿으로 할지 결정 */                                                /* 기본 템플릿은 업무쓰기 창을 열때, 사용자의 별도 선택 없이 템플릿 내용이 바로 채워지는 형태 */}
```

- templateName 만 필수 필드, 나머지 필드는 모두 optional
    
- dueDate, dueDateFlag 의미
    
    - 일정없음
        
        - dueDateFlag:false
            
    - 일정이 있으나, 날짜가 미정인 상태
        
        - dueDateFlag:true dueDate:null
            
    - 일정이 있고, 날짜가 정해진 상태
        
        - dueDateFlag:true dueDate:2019-04-15T12:34:56+09:00

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "1"    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### GET /project/v1/projects/{project-id}/templates

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/templates`
- **설명**: 템플릿 목록 응답 합니다 body, guide 등은 포함하지 않습니다.

#### Request

- Parameters
    

```
    page={}            /* 기본값: 0 */
    size={}            /* 기본값: 20, 최댓값: 100 */
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "",        "templateName": "템플릿 이름",        "project": {            "id": "",            "code": ""        },        "users": {            "to": [{                "type": "member",                "member": {                    "organizationMemberId": "1",                }            },{                "type": "emailuser",                "emailuser": {                    "emailAddress": "",                    "name": ""                }            }],            "cc": [],        },        "subject": "템플릿 테스트",        "dueDate": "",        "dueDateFlag": true,        "milestone": {            "id": "1",            "name": ""        },        "tags": [{            "id": "1"        }],        "isDefault": true,        "priority": ""    }],    "totalCount": 1}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### GET /project/v1/projects/{project-id}/templates/{template-id}

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/templates/{template-id}`
- **설명**: 설명 없음

#### Request

- Parameters
    

```
interpolation={}            /* true false(default) */
```

- `interpolation=true` 인 경우 ${year} 등의 [템플릿 매크로](https://helpdesk.dooray.com/share/pages/9wWo-xwiR66BO5LGshgVTg/2896332917094559861)를 치환하여 응답합니다.

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "templateName": "템플릿 이름",        "project": {            "id": "",            "code": ""        },        "users": {            "to": [{                "type": "member",                "member": {                    "organizationMemberId": "1",                }            },{                "type": "emailuser",                "emailuser": {                    "emailAddress": "",                    "name": ""                }            }],            "cc": [],        },        "body": {            "mimeType": "text/x-markdown",               /* text/html text/x-markdown */            "content": ""        },        "guide": {            "mimeType": "text/x-markdown",               /* text/html text/plain text/x-markdown */            "content": ""        },        "subject": "템플릿 테스트",        "dueDate": "",        "dueDateFlag": true,        "milestone": {            "id": "1",            "name": ""        },        "tags": [{            "id": "1"        }],        "isDefault": true,        "priority": ""    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### PUT /project/v1/projects/{project-id}/templates/{template-id}

- **Method**: `PUT`
- **Path**: `/project/v1/projects/{project-id}/templates/{template-id}`
- **설명**: 설명 없음

#### Request

- Body
    

```
{    "templateName": "요건 등록",                /* 필수 필드 */    "users": {        "to": [{            "type": "member",            "member": {                "organizationMemberId": "1"            }        }, {            "type": "member",            "member": {                "organizationMemberId": "2"            }        }, {            "type": "emailUser",            "emailUser": {                "emailAddress": "",                "name": ""            }        }],        "cc": []    },    "body": {        "mimeType": "text/x-markdown",          /* text/html text/x-markdown */        "content": ""    },    "guide": {                                  /* 템플릿 쓰기 창에서 사용자에게 보여주는 가이드 내용 */        "mimeType": "text/x-markdown",          /* text/html text/x-markdown */        "content": ""    },    "subject": "템플릿 테스트",    "dueDate": "2019-09-25T23:59:00+09:00",    "dueDateFlag": true,    "milestoneId": "1",                         /* 프로젝트에 속한 단계 중 선택, 단계ID */    "tagIds": ["1"],                            /* 프로젝트에 속한 Tag 중 선택, TagID 목록 */    "priority": "none",                         /* hightest, high, normal, low, lowest, none */    "isDefault": false                          /* 템플릿을 해당 프로젝트의 기본 템플릿으로 할지 결정 */                                                /* 기본 템플릿은 업무쓰기 창을 열때, 사용자의 별도 선택 없이 템플릿 내용이 바로 채워지는 형태 */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### DELETE /project/v1/projects/{project-id}/templates/{template-id}

- **Method**: `DELETE`
- **Path**: `/project/v1/projects/{project-id}/templates/{template-id}`
- **설명**: 설명 없음

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

## Project > Posts

### GET /project/v1/posts/{post-id}

- **Method**: `GET`
- **Path**: `/project/v1/posts/{post-id}`
- **설명**: {project-id} 없이 업무 조회

#### Request

- Parameters
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {       "id": "",                                   /* 업무 ID */       "subject": "",                              /* 업무 제목 */       "project": {                                /* 업무가 속한 프로젝트 */           "id": "",                               /* 업무가 속한 프로젝트의 ID */           "code": ""                              /* 업무가 속한 프로젝트의 명칭 */       },       "taskNumber": "",                           /* projectCode/number */       "closed": false,                            /* 업무 완료 상태 */       "createdAt": "",                            /* 업무 생성 날짜시간 ISO8601 포맷 */       "dueDate": "",                              /* 업무 만기 날짜시간 ISO8601 포맷 */       "dueDateFlag": "",       "updatedAt": "",                            /* 업무 업데이트 날짜 시간 */       "number": 1,                                /* 업무 번호. "#{프로젝트명}/{업무번호}" 포맷으로 쓸 때의 {업무번호}. 1 부터 시작 */       "priority": "",       "parent": {                                 /* 현재 업무의 상위 업무 */           "id": "",                               /* 상위업무 ID */           "number": "",                           /* 상위 업무 번호. 참고 상위-하위 업무 관계는 같은 프로젝트 내에서만 가능 */           "subject": ""                           /* 상위 업무 제목 */       },       "workflowClass": "registered",              /* registered | working | closed  각각 등록 진행중 완료  */       "workflow": {           "id": "1",           "name": "등록"       },       "milestone": {                              /*   단계 */           "id": "1",                              /*   단계 ID */           "name": "단계"                         /*   단계 이름 */       },       "tags": [{                                  /* 업무에 달린 태그의 목록 */           "id": ""                                /* 태그 ID */       }],       "body": {           "mimeType": "text/x-markdown",          /* 업무 본문의 content type, text/html, text/x-markdown */           "content": "new body"                   /* 업무 본문 */       },       "users": {                                  /* 업무와 연관된 사용자들 */           "from": {                               /* 업무를 생성한 사람 */               "type": "member",                   /* (member | emailuser) 프로젝트 멤버가 생성할 수도 있고, 이메일로 생성할 수도 있음 */               "member": {                         /* 멤버가 생성한 경우 */                   "organizationmemberid": ""      /* 멤버ID */               }           },           "to": [{                                /* 업무 담당자 목록 */               "type": "member",                   /* member | emailUser | group */                                                   /* 업무 담당자는 멤버(member) 또는 이메일주소(emailUser) 또는 프로젝트 그룹(group) 이 될 수 있음 */               "member": {                         /* 업무 담당자가 멤버인 경우 */                   "organizationMemberId": ""      /* 멤버 ID */               },               "workflow": {                   "id": "1",                   "name": "등록"               }           },{               "type": "emailUser",                /* member | emailUser | group */               "emailUser": {                      /* 업무 담당자에 이메일 주소가 있는 경우 */                   "emailAddress": "",              /* 이메일 주소 */                   "name": ""               },               "workflow": {                   "id": "1",                   "name": "등록"               }           }],           "cc": [{                                /* 업무 참조자 목록 */               "type": "group",               "group": {                          /* "프로젝트 그룹(group)" 이 있는 경우 */                   "projectMemberGroupId": "",     /* 그룹 ID */                   "members": [{                   /* 그룹에 속한 멤버 목록 */                       "organizationMemberId": ""  /* 멤버 ID */                   }]               }           }]       },      "files": [{        "id": "",        "name": "",        "size": ""      }]    }}
```

- HTTP 상태 코드
    
    - 200
        
    - 401
        
    - 403
        
    - 404 post-id 가 존재하지 않는 경우
        
    - 500

#### HTTP Status

- 원문에 별도 명시 없음

### POST /project/v1/post-drafts

- **Method**: `POST`
- **Path**: `/project/v1/post-drafts`
- **설명**: 임시 업무 생성 생성된 임시 업무 ID 와 URL 을 응답합니다. 사용자 브라우저에서 임시 업무를 이어서 쓸 수 있는 쓰기창 URL 이 제공됩니다.

#### Request

- Body
    

```
{    "projectId": "3677278773994971294",             /* 프로젝트 id */     "users": {        "to": [{                                    /* 업무 담당자 목록 */            "type": "member",            "member": {                "organizationMemberId": "3710916047251229765"            }        }, {            "type": "emailUser",            "emailUser": {                "emailAddress": "alencion@alencion.com",                "name": "123"            }        }],        "cc": [{                                    /* 업무 참조자 목록 */            "type": "member",            "member": {                "organizationMemberId": "2"            }        }]    },    "subject": "제목을 입력합니다.",                     /* 필수 필드 */    "body": {        "mimeType": "text/html",                    /* text/html text/x-markdown */        "content": "본문을 입력합니다."                  /* 업무 본문 */    },    "dueDate": "2019-10-08T18:00:00+09:00",         /* 만기일, null 일 수 있음 */    "dueDateFlag": true,                            /* 제거 예정 필드. true 로만 사용하기를 권장 */    "milestoneId": "1",    "tagIds": ["1", "2"],    "priority": "none"                              /* highest, high, normal, low, lowest, none */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "4097351331779866861",        "url": "/task/write/draft/4097351331779866861"    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### POST /project/v1/post-drafts/{post-draft-id}/files

- **Method**: `POST`
- **Path**: `/project/v1/post-drafts/{post-draft-id}/files`
- **설명**: 임시 업무에 첨부파일 추가 파일 관련 API는 다른 API와 동작과정이 다릅니다. 아래 가이드를 참고하시기 바랍니다. [참고 가이드](https://helpdesk.dooray.com/share/pages/9wWo-xwiR66BO5LGshgVTg/3817617091196252578)

#### Request

- Header
    
    - Content-Type: multipart/form-data

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "4097351331779866861"    }}
```

#### HTTP Status

- 200
- 307
- 401
- 403
- 404
- 500

## Project > Projects > Posts

### POST /project/v1/projects/{project-id}/posts

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/posts`
- **설명**: 프로젝트 내에 업무를 생성

#### Request

- Body
    

```
{    "parentPostId": "1",                            /* 하위업무로 만드는 경우 상위업무의 Id 를 지정 */    "users": {        "to": [{                                    /* 업무 담당자 목록 */            "type": "member",            "member": {                "organizationMemberId": "1"            }        }, {            "type": "emailUser",            "emailUser": {                "emailAddress": "",                "name": ""            }        }],        "cc": [{                                    /* 업무 참조자 목록 */            "type": "member",            "member": {                "organizationMemberId": "2"            }        }]    },    "subject": "제목을 입력합니다.",    "body": {        "mimeType": "text/html",                    /* text/html text/x-markdown */        "content": "본문을 입력합니다."             /* 업무 본문 */    },    "dueDate": "2019-10-08T18:00:00+09:00",         /* 만기일, null 일 수 있음 */    "dueDateFlag": true,                            /* 제거 예정 필드. true 로만 사용하기를 권장 */    "milestoneId": "1",    "tagIds": ["1", "2"],    "priority": "none"                              /* highest, high, normal, low, lowest, none */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### GET /project/v1/projects/{project-id}/posts

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/posts`
- **설명**: 업무 목록을 응답합니다.

#### Request

- Parameters
    

```
# 페이징 조건
    page={}                                 /* 기본값 0 */
    size={}                                 /* 기본값 20, 최댓값 100 */

# 필터 조건
    fromEmailAddress={}                     /* From 이메일 주소로 업무 필터링 */
    fromMemberIds={organizationMemberId}    /* 특정 멤버가 작성한 업무 목록 */
    toMemberSize=0,1                                      /* 업무 담당자 수 - 아래 설명 참고 */
    toMemberIds={organizationMemberId}      /* 특정 멤버가 담당자인 업무 목록 */
    ccMemberIds={organizationMemberId}      /* 특정 멤버가 참조자인 업무 목록 */
    tagIds={tagId}                          /* 특정 태그가 붙은 업무 목록 */
    parentPostId={postId}                   /* 특정 업무의 하위 업무 목록 */
    postNumber={업무번호}                   /* 특정 업무의 번호 */
    postWorkflowClasses={},{}               /* backlog registered working closed */
    postWorkflowIds={},{}                   /* 해당 프로젝트에 정의된 workflowId 로 필터 */
    milestoneIds={milestoneId},{}           /* 단계 ID 기준 필터 */
    subjects={}                             /* 업무 제목으로 필터 */

    createdAt={DATE_PATTERN}                /* 생성시간 기준 필터 */
    updatedAt={DATE_PATTERN}                /* 업데이트 기준 필터 */
    dueAt={DATE_PATTERN}                    /* 만기시간 기준 필터 */

    {DATE_PATTERN}
        * today                             /* 오늘 */
        * thisweek                          /* 이번 주*/
        * prev-{N}d                         /* 이전 N 일(day) */
        * next-{N}d                         /* 이후 N 일(day) */
        * 2021-01-01T00:00:00+09:00~2021-01-10T00:00:00+09:00

    참고: 시간표현은 ISO8601 을 따릅니다. 한 주의 시작은 월요일로 정합니다.

# 정렬 조건
    order={}                                /* postDueAt        만기일 기준 정렬, 역순 정렬은 `-` 를 앞에 붙임 */
                                            /* postUpdatedAt    업데이트 기준 정렬 */
                                            /* createdAt        업무 생성일 기준 정렬 */
                                            /* 역순 정렬은 조건 앞에 `-` 를 붙임, 예) order=-createdAt */
```

toMemberSize (업무 담당자 수)

- available values: 0, 1, null
    
    - 0 - 담당자가 없는 업무만 조회
        
    - 1 - toMemberIds와 같이 사용. toMemberIds[0]의 해당 하는 멤버가 혼자 담당인 업무
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{       "id": "",                                   /* 업무 ID */       "subject": "",                              /* 업무 제목 */       "project": {                                /* 업무가 속한 프로젝트 */           "id": "",                                 /* 업무가 속한 프로젝트의 ID */           "code": ""                                /* 업무가 속한 프로젝트의 명칭 */       },       "taskNumber": "",                           /* projectCode/number */       "closed": false,                            /* 업무 완료 상태 */       "createdAt": "",                            /* 업무 생성 날짜시간 ISO8601 포맷 */       "dueDate": "",                              /* 업무 만기 날짜시간 ISO8601 포맷 */       "dueDateFlag": "",       "updatedAt": "",                            /* 업무 업데이트 날짜 시간 */       "number": 1,                                /* 업무 번호. "#{프로젝트명}/{업무번호}" 포맷으로 쓸 때의 {업무번호}. 1 부터 시작 */       "priority": "",       "parent": {                                 /* 현재 업무의 상위 업무 */           "id": "",                               /* 상위업무 ID */           "number": "",                           /* 상위 업무 번호. 참고 상위-하위 업무 관계는 같은 프로젝트 내에서만 가능 */           "subject": ""                           /* 상위 업무 제목 */       },       "workflowClass": "working",                 /* registered | working | closed  각각 등록 진행중 완료  */       "milestone": {                              /* 단계 */           "id": "",                               /*   단계 ID */           "name": ""                              /*   단계 이름 */       },       "tags": [{                                  /* 업무에 달린 태그의 목록 */           "id": ""                                /* 태그 ID */       }],       "users": {                                  /* 업무와 연관된 사용자들 */           "from": {                               /* 업무를 생성한 사람 */               "type": "member",                   /* (member | emailuser) 프로젝트 멤버가 생성할 수도 있고, 이메일로 생성할 수도 있음 */               "member": {                         /* 멤버가 생성한 경우 */                   "organizationmemberid": ""      /* 멤버ID */               }           },           "to": [{                                /* 업무 담당자 목록 */               "type": "member",                   /* member | emailUser | group */                                                   /* 업무 담당자는 멤버(member) 또는 이메일주소(emailUser) 또는 프로젝트 그룹(group) 이 될 수 있음 */               "member": {                         /* 업무 담당자가 멤버인 경우 */                   "organizationMemberId": ""      /* 멤버 ID */               },               "workflow": {                 "id": "1",                 "name": "등록"               }           },{               "type": "emailUser",                /* member | emailUser | group */               "emailUser": {                      /* 업무 담당자에 이메일 주소가 있는 경우 */                   "emailAddress": "",              /* 이메일 주소 */                   "name": ""               },               "workflow": {                 "id": "1",                 "name": "등록"               }           }],           "cc": [{                                /* 업무 참조자 목록 */               "type": "group",               "group": {                          /* "프로젝트 그룹(group)" 이 있는 경우 */                   "projectMemberGroupId": "",     /* 그룹 ID */                   "members": [{                   /* 그룹에 속한 멤버 목록 */                       "organizationMemberId": ""  /* 멤버 ID */                   }]               }           }]       },      "workflow": {        "id": "",        "name": ""      }    }],    "totalCount": 10}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### GET /project/v1/projects/{project-id}/posts/{post-id}

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}`
- **설명**: 업무 상세 응답.

#### Request

- Parameters
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {       "id": "",                                   /* 업무 ID */       "subject": "",                              /* 업무 제목 */       "project": {                                /* 업무가 속한 프로젝트 */           "id": "",                               /* 업무가 속한 프로젝트의 ID */           "code": ""                              /* 업무가 속한 프로젝트의 명칭 */       },       "taskNumber": "",                           /* projectCode/number */       "closed": false,                            /* 업무 완료 상태 */       "createdAt": "",                            /* 업무 생성 날짜시간 ISO8601 포맷 */       "dueDate": "",                              /* 업무 만기 날짜시간 ISO8601 포맷 */       "dueDateFlag": "",       "updatedAt": "",                            /* 업무 업데이트 날짜 시간 */       "number": 1,                                /* 업무 번호. "#{프로젝트명}/{업무번호}" 포맷으로 쓸 때의 {업무번호}. 1 부터 시작 */       "priority": "",       "parent": {                                 /* 현재 업무의 상위 업무 */           "id": "",                               /* 상위업무 ID */           "number": "",                           /* 상위 업무 번호. 참고 상위-하위 업무 관계는 같은 프로젝트 내에서만 가능 */           "subject": ""                           /* 상위 업무 제목 */       },       "workflowClass": "registered",              /* registered | working | closed  각각 등록 진행중 완료  */       "workflow": {           "id": "1",           "name": "등록"       },       "milestone": {                              /*   단계 */           "id": "1",                              /*   단계 ID */           "name": "단계"                         /*   단계 이름 */       },       "tags": [{                                  /* 업무에 달린 태그의 목록 */           "id": ""                                /* 태그 ID */       }],       "body": {           "mimeType": "text/x-markdown",          /* 업무 본문의 content type, text/html, text/x-markdown */           "content": "new body"                   /* 업무 본문 */       },       "users": {                                  /* 업무와 연관된 사용자들 */           "from": {                               /* 업무를 생성한 사람 */               "type": "member",                   /* (member | emailuser) 프로젝트 멤버가 생성할 수도 있고, 이메일로 생성할 수도 있음 */               "member": {                         /* 멤버가 생성한 경우 */                   "organizationmemberid": ""      /* 멤버ID */               }           },           "to": [{                                /* 업무 담당자 목록 */               "type": "member",                   /* member | emailUser | group */                                                   /* 업무 담당자는 멤버(member) 또는 이메일주소(emailUser) 또는 프로젝트 그룹(group) 이 될 수 있음 */               "member": {                         /* 업무 담당자가 멤버인 경우 */                   "organizationMemberId": ""      /* 멤버 ID */               },               "workflow": {                   "id": "1",                   "name": "등록"               }           },{               "type": "emailUser",                /* member | emailUser | group */               "emailUser": {                      /* 업무 담당자에 이메일 주소가 있는 경우 */                   "emailAddress": "",              /* 이메일 주소 */                   "name": ""               },               "workflow": {                   "id": "1",                   "name": "등록"               }           }],           "cc": [{                                /* 업무 참조자 목록 */               "type": "group",               "group": {                          /* "프로젝트 그룹(group)" 이 있는 경우 */                   "projectMemberGroupId": "",     /* 그룹 ID */                   "members": [{                   /* 그룹에 속한 멤버 목록 */                       "organizationMemberId": ""  /* 멤버 ID */                   }]               }           }]       },      "files": [{        "id": "",        "name": "",        "size": ""      }]    }}
```

- HTTP 상태 코드
    
    - 200
        
    - 401
        
    - 403
        
    - 404 project-id, post-id 가 존재하지 않는 경우
        
    - 500

#### HTTP Status

- 원문에 별도 명시 없음

### PUT /project/v1/projects/{project-id}/posts/{post-id}

- **Method**: `PUT`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}`
- **설명**: 업무 수정.

#### Request

- Body
    

```
{    "users": {        "to": [{                                    /* 업무 담당자 목록 */            "type": "member",            "member": {                "organizationMemberId": "1"            }        }, {            "type": "emailUser",            "emailUser": {                "emailAddress": "",                "name": ""            }        }],        "cc": [{                                    /* 업무 참조자 목록 */            "type": "member",            "member": {                "organizationMemberId": "2"            }        }]    },    "subject": "제목을 입력합니다.",    "body": {        "mimeType": "text/html",                    /* text/html text/x-markdown */        "content": "본문을 입력합니다."             /* 업무 본문 */    },    "version": 5,                                   /* null인경우 최신 버전으로 적용, version이 명시된 경우 수정하려는 버전과 다른경우 conflict 409 응답 */    "dueDate": "2019-10-08T18:00:00+09:00",         /* 만기일, null 일 수 있음 */    "dueDateFlag": true,                            /* 제거 예정 필드. true 로만 사용하기를 권장 */    "milestoneId": "1",    "tagIds": ["1", "2"],    "priority": "none"                              /* hightest, high, normal, low, lowest, none */}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": null}
```

- HTTP 상태 코드
    
    - 200
        
    - 401
        
    - 403
        
    - 404 project-id, post-id 가 존재하지 않는 경우
        
    - 500

#### HTTP Status

- 원문에 별도 명시 없음

### PUT /project/v1/projects/{project-id}/posts/{post-id}/to/{organization-member-id}

- **Method**: `PUT`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/to/{organization-member-id}`
- **설명**: 담당자(organization-member-id) 1명의 상태를 변경함 organization-member-id외에 편의상 "me"를 허용 (요청자)

#### Request

- Body
    

```
{  "workflowId": ""}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": null}
```

- HTTP 상태 코드
    
    - 200
        
    - 401
        
    - 403
        
    - 404 project-id, post-id 가 존재하지 않는 경우
        
    - 500

#### HTTP Status

- 원문에 별도 명시 없음

### POST /project/v1/projects/{project-id}/posts/{post-id}/set-workflow

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/set-workflow`
- **설명**: 업무 전체의 상태를 변경

#### Request

- Body
    

```
{  "workflowId": ""}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

- HTTP 상태 코드
    
    - 200
        
    - 401
        
    - 403
        
    - 404 project-id, post-id 가 존재하지 않는 경우
        
    - 500

#### HTTP Status

- 원문에 별도 명시 없음

### POST /project/v1/projects/{project-id}/posts/{post-id}/set-done

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/set-done`
- **설명**: 업무 상태를 완료로 변경 업무 완료 클래스내에 workflow 가 여러가지인 경우, 대표 상태로 변경 완료 이전으로 되어 있던 담당자들의 상태가 모두 변경됨

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

- HTTP 상태 코드
    
    - 200
        
    - 401
        
    - 403
        
    - 404 project-id, post-id 가 존재하지 않는 경우
        
    - 500

#### HTTP Status

- 원문에 별도 명시 없음

### POST /project/v1/projects/{project-id}/posts/{post-id}/set-parent-post

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/set-parent-post`
- **설명**: `{post-id}` 업무의 상위 업무 설정 계층 구조 설정은 할 수 없습니다. 즉, 상위업무를 가진 하위업무를 상위 업무로 설정할 수 없습니다.

#### Request

- Body
    

```
{    "parentPostId": "1" // 상위 업무로 설정할 업무의 id}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "post": {            "id": ""        },        "project": {                                /* 업무가 속한 프로젝트 */           "id": "",                               /* 업무가 속한 프로젝트의 ID */        },    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### POST /project/v1/projects/{project-id}/posts/{post-id}/move

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/move`
- **설명**: 다른 프로젝트로 이동 단계 및 태그는 정보가 사라짐.

#### Request

- Body
    

```
{    "targetProjectId": "1",         /* 선택필드, 대상 프로젝트, 지정되지 않은경우 동일 프로젝트로 간주 */    "includeSubPosts": true         /* default: true */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "post": {            "id": ""        },        "project": {                                /* 업무가 속한 프로젝트 */           "id": "",                               /* 업무가 속한 프로젝트의 ID */        },    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### POST /project/v1/projects/{project-id}/posts/{post-id}/files

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/files`
- **설명**: 업무 파일 등록 파일 관련 API는 다른 API와 동작과정이 다릅니다. 아래 가이드를 참고하시기 바랍니다. [참고 가이드](https://helpdesk.dooray.com/share/pages/9wWo-xwiR66BO5LGshgVTg/3817617091196252578)

#### Request

- Header
    
    - Content-Type: multipart/form-data

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {       "id": ""    }}
```

- HTTP 상태 코드
    
    - 200
        
    - 307
        
    - 401
        
    - 403
        
    - 404 project-id, post-id 가 존재하지 않는 경우
        
    - 500

#### HTTP Status

- 원문에 별도 명시 없음

### GET /project/v1/projects/{project-id}/posts/{post-id}/files

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/files`
- **설명**: general 타입만 응답

#### Request

- Parameters
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "totalCount": "1",    "result": [        {        "id": "",        "name": "",        "size": "",        "mimeType":"",        "createdAt": "2014-10-08T19:20:23+09:00",        "creator": {            "type": "member",   /* member, emailUser */            "member": {                "organizationMemberId": 1            }        }      }    ]}
```

- HTTP 상태 코드
    
    - 200
        
    - 401
        
    - 403
        
    - 404 project-id, post-id 가 존재하지 않는 경우
        
    - 500
        
- 생성자가 내부 멤버인 경우
    

```
{    "creator": {        "type": "member",        "member": {            "organizationMemberId": 1        }    }}
```

- 생성자가 이메일 유저인 경우 (이메일 수신이 댓글로 달리는 경우)
    

```
{    "creator": {        "type": "emailUser",        "emailUser": {            "emailAddress": "",            "name": ""        }    }}
```

#### HTTP Status

- 원문에 별도 명시 없음

### GET /project/v1/projects/{project-id}/posts/{post-id}/files/{file-id}?media=meta

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/files/{file-id}?media=meta`
- **설명**: 파일 상세정보

#### Request

- Parameters
    

```
  media=meta        /* 파일의 메타 정보 응답 */
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "name": "",        "size": "",        "mimeType":"",        "createdAt": "2014-10-08T19:20:23+09:00",        "creator": {            "type": "member",   /* member, emailUser */            "member": {                "organizationMemberId": 1            }        }    }}
```

- HTTP 상태 코드
    
    - 200
        
    - 401
        
    - 403
        
    - 404 project-id, post-id 가 존재하지 않는 경우
        
    - 500

#### HTTP Status

- 원문에 별도 명시 없음

### GET /project/v1/projects/{project-id}/posts/{post-id}/files/{file-id}?media=raw

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/files/{file-id}?media=raw`
- **설명**: 업무 첨부파일 다운로드 파일 관련 API는 다른 API와 동작과정이 다릅니다. 아래 가이드를 참고하시기 바랍니다. [참고 가이드](https://helpdesk.dooray.com/share/pages/9wWo-xwiR66BO5LGshgVTg/3817617091196252578)

#### Request

- Parameters
    

```
  media=raw
```

#### Response

- 파일 다운로드
    
- HTTP 상태 코드
    
    - 200
        
    - 307
        
    - 401
        
    - 403
        
    - 404 project-id, post-id 가 존재하지 않는 경우
        
    - 500

#### HTTP Status

- 원문에 별도 명시 없음

### DELETE /project/v1/projects/{project-id}/posts/{post-id}/files/{file-id}

- **Method**: `DELETE`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/files/{file-id}`
- **설명**: 설명 없음

#### Request

- 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

- HTTP 상태 코드
    
    - 200
        
    - 401
        
    - 403
        
    - 404 project-id, post-id 가 존재하지 않는 경우
        
    - 500

#### HTTP Status

- 원문에 별도 명시 없음

## Project > Projects > Posts > Logs

### POST /project/v1/projects/{project-id}/posts/{post-id}/logs

- **Method**: `POST`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/logs`
- **설명**: 업무에 댓글을 생성

#### Request

- Body
    

```
{    "attachFileIds": ["{attach-file-id}"],    "body": {        "content": "",        "mimeType": "text/x-markdown"           /* text/x-markdown | text/html */    }}
```

`attachFileIds` 필드는 [업무에 파일 등록 API](https://helpdesk.dooray.com/share/pages/9wWo-xwiR66BO5LGshgVTg/2939987647631384419#POST-%2Fproject%2Fv1%2Fprojects%2F%7Bproject-id%7D%2Fposts%2F%7Bpost-id%7D%2Ffiles) 요청하시고 응답으로 받은 `id` 값을 넣어주실 수 있습니다.

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### GET /project/v1/projects/{project-id}/posts/{post-id}/logs

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/logs`
- **설명**: 업무 댓글 목록 확인

#### Request

- Parameters:
    

```
    page={}             /* 기본값 0 */
    size={}             /* 기본값 20, 최댓값 100 */
    order={}            /* createdAt   기본값,오래된것부터
                          -createdAt  최근것부터
                          존재하지 않을 시 log-id 기준으로 오래된 순 반환
                          */
```

#### Response

```
{    "header":{        "isSuccessful":true,        "resultCode":0,        "resultMessage":""    },    "totalCount":"1",    "result":[        {            "id":"1",            "post": {                "id": ""            },            "type":"comment",                           /* comment | event */            "subtype":"general",                        /* general | from_email | sent_email */            "createdAt":"2014-10-08T19:23:32+09:00",            "modifiedAt":"2014-10-08T19:23:32+09:00",            "creator":{                "type":"member",                "member":{                    "organizationMemberId":1                }            },            "mailUsers":{                "from":{                    "name":"",                    "emailAddress":""                },                "to":[                    {                        "name":"",                        "emailAddress":""                    }                ],                "cc":[                    {                        "name":"",                        "emailAddress":""                    }                ]            },            "body":{                "mimeType":"",                "content":"최종 기획 확인 바랍니다."            }        }    ]}
```

- 이벤트 생성자가 내부 멤버인 경우
    

```
{    "creator": {        "type": "member",        "member": {            "organizationMemberId": 1        }    }}
```

- 이벤트 생성자가 이메일 유저인 경우 (이메일 수신이 댓글로 달리는 경우)
    

```
{    "creator": {        "type": "emailUser",        "emailUser": {            "emailAddress": "",            "name": ""        }    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### GET /project/v1/projects/{project-id}/posts/{post-id}/logs/{log-id}

- **Method**: `GET`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/logs/{log-id}`
- **설명**: 업무 댓글 내용을 확인

#### Request

- 없음

#### Response

- Body
    

```
{   "header":{      "isSuccessful":true,      "resultCode":0,      "resultMessage":""   },   "result":{      "id":"",      "post":{         "id":""      },      "type":"",      "subtype":"",      "createdAt":"",      "creator":{         "type":"member",         "member":{            "organizationMemberId":""         }      },      "mailUsers":{         "from":{            "name":"",            "emailAddress":""         },         "to":[            {               "name":"",               "emailAddress":""            }         ],         "cc":[            {               "name":"",               "emailAddress":""            }         ]      },      "body":{         "mimeType":"text/html",         "content":""      },      "files": [        {          "id": "",          "name": "",          "size": 0        }      ]   }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### PUT /project/v1/projects/{project-id}/posts/{post-id}/logs/{log-id}

- **Method**: `PUT`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/logs/{log-id}`
- **설명**: 업무 댓글 수정 이메일로 발송된 메일은 수정이 불가능함

#### Request

```
{    "attachFileIds": ["{attach-file-id}"],    "body":{        "mimeType":"",        "content":"최종 기획 확인 바랍니다."    }}
```

`attachFileIds` 필드는 [업무에 파일 등록 API](https://helpdesk.dooray.com/share/pages/9wWo-xwiR66BO5LGshgVTg/2939987647631384419#POST-%2Fproject%2Fv1%2Fprojects%2F%7Bproject-id%7D%2Fposts%2F%7Bpost-id%7D%2Ffiles) 요청하시고 응답으로 받은 `id` 값을 넣어주실 수 있습니다.

#### Response

```
{    "header":{        "isSuccessful":true,        "resultCode":0,        "resultMessage":""    },    "result":null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### DELETE /project/v1/projects/{project-id}/posts/{post-id}/logs/{log-id}

- **Method**: `DELETE`
- **Path**: `/project/v1/projects/{project-id}/posts/{post-id}/logs/{log-id}`
- **설명**: 업무 댓글 삭제

#### Request

- 없음

#### Response

```
{    "header":{        "isSuccessful":true,        "resultCode":0,        "resultMessage":""    },    "result":null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

## Calendar > Calendars

### POST /calendar/v1/calendars

- **Method**: `POST`
- **Path**: `/calendar/v1/calendars`
- **설명**: 설명 없음

#### Request

- 개인 캘린더의 경우
    

```
{    "name": "개인업무",    "type": "private",                  /* private */    "calendarMemberList": [{            /* 공유멤버, type 이 private 인 경우만 가능, */        "type": "member",               /* member | distributionList */        "member": {            "organizationMemberId": ""        },        "role": "view"            /* delegatee, all, read_write, view, opaque_view */    }, {        "type": "distributionList",     /* member | distributionList */        "distributionList": {            "emailAddress": ""        },        "role": "view"            /* delegatee, all, read_write, view, opaque_view */    }],    "me": { /* 개인 설정 */        "color": "ffffff",        "notification": {            "enabled": true,            "alarms": [{                "action": "mail",                        /* mail app */                "trigger": "TRIGGER:-PT10M",             /* rfc2445, duration, trigger */                "wholeDayTrigger": "TRIGGER:-PT10M",     /* rfc2445, duration, trigger */            },            {                "action": "custom",                      /* mail app */                "trigger": "TRIGGER:-PT10M",             /* rfc2445, duration, trigger */                "wholeDayTrigger": "TRIGGER:-PT10M",     /* rfc2445, duration, trigger */                "option": {                        "type": "dooray",                        "params": {                            "channelIdList": [] /* channelId*/                        }                    }            },            {                "action": "custom",                "trigger": "TRIGGER:-PT10M",                "wholeDayTrigger": "TRIGGER:-PT10M",                "option": {                    "type": "slack",                    "params": {                        "url": "" /* hook url */                    }                }            }]        }    }}
```

- 프로젝트 캘린더는 지원하지 않음
    
- 구독 캘린더의 경우
    

```
{        "name": "한국 공휴일 구독",        "type": "subscription",        "me": {            "color": "#ffffff"        },        "calendarUrl":""}
```

- `color` 필드는 만드는 사용자 개인에게 할당되는 값.

#### Response

```
    {        "header": {            "isSuccessful": true,            "resultCode": 0,            "resultMessage": ""        },        "result": {            "id": ""        }    }
```

#### HTTP Status

- 원문에 별도 명시 없음

### GET /calendar/v1/calendars

- **Method**: `GET`
- **Path**: `/calendar/v1/calendars`
- **설명**: 캘린더 목록 api 구독캘린더는 응답하지 않음 프로젝트 캘린더 (추후 제공 예정, 일정 미정)

#### Request

- Parameters
    

```
    size={}
    page={}             /* 0 이 기본값 */
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{ // 사용자 개인 캘린더 (private)        "id": "1",        "name": "내 캘린더",        "type": "private", // private, project, subscription        "createdAt": "",        "ownerOrganizationMemberId": "",        "me": {            "default": "true",            "color": "#333333",            "listed": "true",            "checked": "true",            "role": "owner",            "order": 1        }    }, { // 프로젝트 공유 캘린더 (project, 추후 제공 예정)        "id": "3",        "name": "개발프로젝트", // 프로젝트 코드명과 동일함        "type": "project",        "createdAt": "",        "projectId": "1",        "ownerOrganizationMemberId": "",        "me": {            "default": "false",            "color": "#ffffff",            "listed": "true",            "checked": "false",            "role": "owner",            "order": 2 /*  */        }    }],    "totalCount": "2"}
```

#### HTTP Status

- 200
- 401
- 403

### GET /calendar/v1/calendars/{calendar-id}

- **Method**: `GET`
- **Path**: `/calendar/v1/calendars/{calendar-id}`
- **설명**: 캘린더 상세 api

#### Request

- 없음

#### Response

- 개인캘린더에 위임정보가 있는 경우 응답에 포함
    
- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "1",        "name": "내 캘린더",        "type": "private", // private, project        "createdAt": "",        "ownerOrganizationMemberId": "",        "calendarMemberList": [{            "type": "member",            "member": {                "organizationMemberId": ""            },            "role": "owner"        }, {            "type": "member",            "member": {                "organizationMemberId": ""            },            "role": "view" /* owner, delegatee, all, read_write, view, opaque_view */        }],        "me": {                "role": "owner",                "color": "#333333",                "listed": true,                "checked": false,                "order": 1,                "default": true            },    }}
```

#### HTTP Status

- 200
- 401
- 403

### DELETE /calendar/v1/calendars/{calendar-id}

- **Method**: `DELETE`
- **Path**: `/calendar/v1/calendars/{calendar-id}`
- **설명**: 캘린더 삭제

#### Request

- Parameters
    

|#|name|type|available value|default|desc|
|---|---|---|---|---|---|
|1|calendar-id|path|number|-|캘린더 id|

- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403

### PUT /calendar/v1/calendars/{calendar-id}/members

- **Method**: `PUT`
- **Path**: `/calendar/v1/calendars/{calendar-id}/members`
- **설명**: 캘린더 멤버 설정 캘린더 마스터 멤버는 수정할 수 없습니다. 마스터 외 캘린더에 속한 멤버를 설정합니다. (override 방식으로 동작)

#### Request

- Parameters
    

|#|name|type|available value|default|desc|
|---|---|---|---|---|---|
|1|calendar-id|path|number|-|캘린더 id|

- Body
    

```
{    "calendarMemberList": [        {                                           /* 공유멤버, type 이 private 인 경우만 가능, */            "type": "member",               /* member | distributionList */            "member": {                "organizationMemberId": ""            },            "role": "view"            /* delegatee, all, read_write, view, opaque_view */        },        {            "type": "distributionList",     /* member | distributionList */            "distributionList": {                "emailAddress": ""            },            "role": "view"            /* delegatee, all, read_write, view, opaque_view */        }    ]}
```

role

- delegatee - 마스터 대신 일정 관리
    
- all - 캘린더 및 일정 관리
    
- read_write - 일정 관리
    
- view - 일정 조회 (상세 정보 확인)
    
- opaque_view - 일정 있음/없음만 조회 (상세 정보 숨김)
    

organizationMemberId / emailAddress

- 두레이에 존재하지 않는 organizationMemberId 혹은 distributionList.emailAddress(그룹메일 이메일 주소) 라면, 무시 됩니다.

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultMessage": "",        "resultCode": 0    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403

## Calendar > Calendars > Events

### POST /calendar/v1/calendars/{calendar-id}/events

- **Method**: `POST`
- **Path**: `/calendar/v1/calendars/{calendar-id}/events`
- **설명**: 일정을 등록

#### Request

- Body
    

```
{    "users": {        "to": [{            "type": "member",            "member": {                "organizationMemberId": "1"            }        }, {            "type": "member",            "member": {                "organizationMemberId": "2"            }        }, {            "type": "emailUser",            "emailUser": {                "emailAddress": "hyde@nhnent.com",                "name": ""            }        }],        "cc": [{            "type": "member",            "member": {                "organizationMemberId": "4"            }        }]    },    "subject": "두레이 캘린더 스펙 회의",    "body": {        "mimeType": "text/html",        "content": "캘린더 스펙 협의를 위한 회의 입니다. ... ",    },    "startedAt": "2015-09-16T11:30:00+09:00",    "endedAt": "2015-09-16T12:30:00+09:00",    "wholeDayFlag": false,                  /* 종일 일정인 경우 true */    "location": "4-5 회의실",    "recurrenceRule": {                     /* 반복 일정인 경우, 반복 일정 규칙 */        "frequency": "",                    /* daily, weekly, monthly, yearly  */        "interval": 1,        "until": "",                        /* datetime 반복 종료 날짜 */        "byday": "",                        /* SU, MO, TU, WE, TH, FR, ST, 1 MO, 2 TU, -1 WE, -2 TH etc. */        "bymonth": "",                      /* 1 - 12 */        "bymonthday": "",                   /* 1 - 31 */        "timezoneName":"Asia/Seoul"    },    "personalSettings": {        "alarms": [{            "action": "mail",               /* mail app */            "trigger": "TRIGGER:-PT10M"     /* rfc2445, duration, trigger */        }],        "busy": true,                       /* true: 바쁨, false: 한가함 표시 */        "class": "public"                   /* pubilc: 공개, private: 비공개 */    }}
```

wholeDayFlag 가 `true` 인 경우, `startdAt`, `endedAt` 포맷은 다음과 같습니다.

```
    "startedAt": "2015-09-08+09:00",
    "endedAt": "2015-09-09+09:00",
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""                            /* 생성된 event id */    }}
```

#### HTTP Status

- 200
- 401
- 403
- 500

### GET /calendar/v1/calendars/*/events

- **Method**: `GET`
- **Path**: `/calendar/v1/calendars/*/events`
- **설명**: 일정(이벤트) 목록 api(최대 1년치) 일정(이벤트) 목록 응답시에는 본문(body) 포함되지 않음 `구독캘린더는 일정(이벤트) 목록에 포함하지 않음`

#### Request

- Parameters
    

```
    timeMin="2014-10-08T09:30:00+09:00" # 필수 - 이 시간 이후(inclusive)의 일정(이벤트)를 응답
    timeMax="2014-10-09T09:30:00+09:00" # 필수 - 이 시간 미만(exclusive)의 일정(이벤트)를 응답
    calendars=1,2,3,4                   # calenadarId List
    postType=toMe                       # toMe, toCcMe, fromToCcMe
    category=general                    # general, post, milestone
```

`timeMin` 와 `timeMax` 쿼리 파라미터는 필수 입니다.

##### 요청 예제

```
# calendars(1,2,3)에 속하는 일정 중 2020년 8월의 일정
.../events?calendars=1,2,3&timeMin="2020-08-01T00:00:00+09:00"&timeMax="2020-09-01T00:00:00+09:00"
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [        /* 사용자 개인 캘린더의 일정 */        {            "id": "1",            "masterScheduleId": "1",            "calendar": {                "id": "1",                "name": "내 캘린더"            },            "recurrenceId": null,            "startedAt": "2015-09-08T10:30:00+09:00",            "endedAt": "2015-09-08T11:30:00+09:00",            "location": "4-5 회의실",            "subject": "출시계획회의",            "createdAt": "2014-10-18T09:30:00+09:00",            "updatedAt": "2014-10-28T09:30:00+09:00",            "category": "general",            "wholeDayFlag": false,            "tenant": {                "id": ""                        /* 테넌트 ID */            },            "uid": "1@dooray.com",            "recurrenceType": "none",           /* none, modified, unmodified */            "conferencing": {                   /* 화상회의 */                "key": "d8dc14e0-7c84-11e9-82bd-a16c37b70ab4",                "serviceType": "roundee",                "url": "https://www.roundee.io/schedule/d8dc14e0-7c84-11e9-82bd-a16c37b70ab4"            },            "users": {                          /* 일정 목록 응답에는 users 포함되지 않음 */            },            "me": {                "type": "member",                "member": {                    "organizationMemberId": "1",                    "emailAddress": "",                    "name": ""                },                "status": "accepted",                "userType": "to"                /* from, to, cc */            }        },        /* 프로젝트 캘린더의 일정 (추후 제공 예정) */        {            "id": "3",            "masterScheduleId": "3",            "calendar": {                "id": "3",                "name": "개발프로젝트"            },            "recurrenceId": null,            "startedAt": "2015-09-08T10:30:00+09:00",            "endedAt": "2015-09-08T11:30:00+09:00",            "location": null,            "subject": "프로젝트 회고",            "createdAt": "2014-10-18T09:30:00+09:00",            "updatedAt": "2014-10-28T09:30:00+09:00",            "category": "general",            "users": {            },            "me": {                "type": "member",                "member": {                    "organizationMemberId": "1",                    "emailAddress": "",                    "name": ""                },                "status": "accepted",                "userType": "to" /* from, to, cc */            },            "tenant": {                "id": "",                /* 테넌트 ID */            },            "uid": "3@dooray.com",            "recurrenceType": "none"        },        /* 프로젝트 캘린더의 업무 (추후 제공 예정) */        {            "id": "3234234",                        /* post-id 를 응답 */            "masterScheduleId": "3234234",          /* post-id 를 응답 */            "calendar": {                "id": "3",                "name": "개발프로젝트"            },            "project": {                "id": "3",                "name": "개발프로젝트"            },            "recurrenceId": null,            "startedAt": null,            "endedAt": null,            "dueDate": "2014-11-28T09:00:00+09:00", /* post 를 일정 형태로 보는 경우에만 값이 있음 */            "location": null,            "subject": "버그 1",            "createdAt": "2014-10-18T09:30:00+09:00",            "updatedAt": "2014-10-28T09:30:00+09:00",            "category": "post",            "users": null,                          /* users 정보는 필요한 경우에, detailUrl 을 내용을 확인하도록 함. */                                                    /* 업무의 users 의 상태는, "참석, 미정, 불참"의 정보가 아니라서, 캘린더 목록에서는 의미가 없음. */            "tenant": {                "id": ""                            /* 테넌트 ID */            },            "uid": "3234234+post@dooray.com",            "recurrenceType": "none"        },        // 프로젝트 캘린더의 단계 (추후 제공 예정)        {            "id": "12",                             /* milestone-id 를 응답 */            "masterScheduleId": "12",               /* milestone-id 를 응답 */            "calendar": {                "id": "3",                "name": "개발프로젝트"            },            "project": {                "id": "3",                "name": "개발프로젝트"            },            "recurrenceId": null,            "startedAt": "2016-07-07T10:00:00+09:00",            "endedAt": "2016-08-07T10:00:00+09:00",            "dueDate": null,            "location": null,            "subject": "단계 23",            "createdAt": "2014-10-18T09:30:00+09:00",            "updatedAt": "2014-10-28T09:30:00+09:00",            "category": "post",            "users": null,                          /* 단계은 from, to, cc 모두 의미가 없음. */            "tenant": {                "id": ""                            /* 테넌트 ID */            },            "uid": "12+milestone@dooray.com",            "recurrenceType": "none"        }    ]}
```

#### HTTP Status

- 200
- 401
- 403

### GET /calendar/v1/calendars/{calendar-id}/events/{event-id}

- **Method**: `GET`
- **Path**: `/calendar/v1/calendars/{calendar-id}/events/{event-id}`
- **설명**: 일정(이벤트) 상세 조회 내용(body 필드) 포함

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "1",        "masterScheduleId": "1",        "calendar": {            "id": "1",            "name": "내 캘린더"        },        "recurrenceId": null,        "startedAt": "2015-09-08T10:30:00+09:00",        "endedAt": "2015-09-08T11:30:00+09:00",        "location": "4-5 회의실",        "subject": "출시계획회의",        "body": {            "mimeType": "",            "content": "",        },        "createdAt": "2014-10-18T09:30:00+09:00",        "updatedAt": "2014-10-28T09:30:00+09:00",        "category": "general",        "wholeDayFlag": false,        "users": {            "from": {                                       /* organizer 의 의미 */                "type": "member",                "member": {                    "organizationMemberId": "1",                    "name": "",                    "emailAddress": ""                },                "status": ""            },            "to": [{                "type": "member",                "member": {                    "organiztaionMemberId": "1",                    "name": "",                    "emailAddress": ""                },                "status": "accepted"                        /* accepted|declined|tentative|not_confirmed */                                                            /* post인 경우 기본 accepted 상태로 정의 */            }],            "cc": [{                    "type": "member",                    "member": {                        "organizationMemberId": "2",                        "name": "",                        "emailAddress": ""                    },                    "status": "accepted"                    /* accepted|declined|tentative|not_confirmed */                                                            /* post인 경우 기본 accepted 상태로 정의 */                },                {                    "type": "emailUser",                    "emailUser": {                        "emailAddress": "jordan@nhn.com",                        "name": ""                    },                    "status": "accepted"                }            ]        },        "me": {            "type": "member",            "member": {                "organizationMemberId": "1",                "name": "",                "emailAddress": ""            },            "status": "accepted",            "userType": "to" /* from, to, cc */        },        "files": [{            "id": "",            "name": "",            "size": ""        }],        "tenant": {            "id": "",                         /* 테넌트 ID */        },        "uid": "1@dooray.com",        "recurrenceType": "none",             /* none(반복일정 아님), modified(이 일정만 수정 경우), unmodified */        "recurrenceRule": {                   /* 반복 일정인 경우, 반복 일정 룰 */            "frequency": "",                  /* daily, weekly, monthly, yearly  */            "interval": 1,            "until": "",                      /* datetime  */            "byday": "",                      /* SU, MO, TU, WE, TH, FR, ST, 1 MO, 2 TU, -1 WE, -2 TH etc. */            "bymonth": "",                    /* 1 - 12 */            "bymonthday": ""                  /* 1 - 31 */        }    }}
```

#### HTTP Status

- 200
- 401
- 403

### PUT /calendar/v1/calendars/{calendar-id}/events/{event-id}

- **Method**: `PUT`
- **Path**: `/calendar/v1/calendars/{calendar-id}/events/{event-id}`
- **설명**: 일정(이벤트) 수정 빈 값이 아닌 필드만 업데이트 함

#### Request

- Body
    

```
{    "users": {        "to": [{            "type": "member",            "member": {                "organizationMemberId": "1"            }        }, {            "type": "emailUser",            "emailUser": {                "emailAddress": "hyde@nhnent.com",                "name": "홍길동"            }        }],        "cc": [{            "type": "member",            "member": {                "organizationMemberId": "4"            }        }]    },    "subject": "두레이 캘린더 스펙 회의",    "body": {        "mimeType": "text/html",        "content": "캘린더 스펙 협의를 위한 회의 입니다. ... ",    },    "startedAt": "2015-09-16T11:30:00+09:00",    "endedAt": "2015-09-16T12:30:00+09:00",    "wholeDayFlag": false,                  /* 종일 일정인 경우 true */    "location": "4-5 회의실",    "recurrenceRule": {                     /* 반복 일정인 경우, 반복 일정 규칙 */        "frequency": "",                    /* daily, weekly, monthly, yearly  */        "interval": 1,        "until": "",                        /* datetime 반복 종료 날짜 */        "byday": "",                        /* SU, MO, TU, WE, TH, FR, ST, 1 MO, 2 TU, -1 WE, -2 TH etc. */        "bymonth": "",                      /* 1 - 12 */        "bymonthday": "",                   /* 1 - 31 */        "timezoneName":"Asia/Seoul"    },    "personalSettings": {        "alarms": [{            "action": "mail",               /* mail app */            "trigger": "TRIGGER:-PT10M"     /* rfc2445, duration, trigger */        }],        "busy": true,                       /* true: 바쁨, false: 한가함 표시 */        "class": "public"                   /* pubilc: 공개, private: 비공개 */    }}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403

### POST /calendar/v1/calendars/{calendar-id}/events/{event-id}/delete

- **Method**: `POST`
- **Path**: `/calendar/v1/calendars/{calendar-id}/events/{event-id}/delete`
- **설명**: 이벤트를 삭제합니다.

#### Request

- Body
    

```
{    "deleteType": "this" // this - 해당 이벤트만 삭제, wholeFromThis - 해당 이벤트 이후 반복 이벤트 삭제, whole - 전체 반복 이벤트 삭제}
```

- curl example
    

단순 단건 이벤트 삭제

```
curl --location 'https://api.dooray.com/calendar/v1/calendars/3216797327178181418/events/3748560866668749754/delete' \
--header 'Authorization: dooray-api {TOKEN}' \
--header 'Content-Type: application/json'
```

반복 이벤트 삭제

```
curl --location 'https://api.dooray.com/calendar/v1/calendars/3216797327178181418/events/3748560866668749754-20240228T013000Z/delete' \
--header 'Authorization: dooray-api {TOKEN}' \
--header 'Content-Type: application/json' \
--data '{
    "deleteType": "wholeFromThis"
}'
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403

## Drive > Drives

### GET /drive/v1/drives

- **Method**: `GET`
- **Path**: `/drive/v1/drives`
- **설명**: 드라이브 목록을 확인

#### Request

- Parameters
    

```
  projectId={}
  type={}               /* private project */
  scope={}              /* type이 project인 경우, private public */
  state=active,archived /* 요청값이 없으면, default=active */
```

- type
    
    - private: 개인 드라이브 /* default*/
        
    - project: 프로젝트 트라이브
        
- scope: type이 project 인경우
    
    - private: 일반 프로젝트의 드라이브 /* default*/
        
    - public: 공개 프로젝트의 드라이브
        
- state=active, archived
    
    - 프로젝트 상태가 active 또는 archived 인 프로젝트 드라이브 목록요청
        
    - state 종류는 다음과 같음: active|archived|deleted
        
- NOTES
    
    - type, scope, state 는 프로젝트 필터링의 맥락을 차용
        
    - 쓰기만 공개 프로젝트 드라이브는 우선 열지 않음
        

##### 요청 예제

```
GET /drive/v1/drives?type=private                   # 개인드라이브 조회
GET /drive/v1/drives?type=project&scope=private     # 일반 프로젝트 드라이브 조회
GET /drive/v1/drives?type=project&scope=public      # 공개 프로젝트 드라이브 조회
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "",        "project": {            "id": ""        },        "name": null,                           /* 개인 드라이브는 이름이 없음 */        "type": "private"                       /* project, private */    }, {        "id": "",        "project": {            "id": ""        },        "name": "{project-name}",               /* 프로젝트 이름 */        "type": "project"                       /* project, private */    }],    "totalCount": 2,}
```

#### HTTP Status

- 200
- 401
- 403
- 500

### GET /drive/v1/drives/{drive-id}

- **Method**: `GET`
- **Path**: `/drive/v1/drives/{drive-id}`
- **설명**: 드라이브 하나의 정보를 확인

#### Request

없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "project": {            "id": ""        },        "name": null,                         /* 개인 드라이브는 이름이 없음 */        "type": "private",                    /* project, private */        "members": [{            "organiationMemberId": "1",            "role": "owner"        }]    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### GET /drive/v2/drives/{drive-id}/changes

- **Method**: `GET`
- **Path**: `/drive/v2/drives/{drive-id}/changes`
- **설명**: 드라이브 내에 변경사항을 응답합니다.

#### Request

- Parameters
    
    - latestRevision - 조회할 변경사항 기준 점 (기본 0)
        
    - fileId - latestRevision과 fileId에 해당하는 변경사항 이후 조회시 사용
        
    - size - 조회할 개수 (기본 20, limit 200)
        
    - ex)
        
        - revision=1&size=10 - revision=1 이후 변경된 10개 조회
            
        - revision=1&fileId=1001&size=30 - revision=1, fileId가 1001이후 변경된 30개의 목록

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": [{       "revision": "",      "changeType": "",           /* updated | deleted */      "file": {          "id": "",          "type": "",             /* folder | file */          "revision": "",         /* 위의 revision 과 동일함 */          "version": 1,           /* changeType 이 deleted 인 경우 데이타 없음 */          "size": 1,          "name": "",             /* changeType 이 deleted 인 경우 데이타 없음 */          "path": "",             /* changeType 이 deleted 인 경우 데이타 없음 */          "hash": ""              /* changeType 이 deleted 인 경우 데이타 없음 */      }  }]}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

## Drive > Files

### GET /drive/v1/files/{file-id}?media=meta

- **Method**: `GET`
- **Path**: `/drive/v1/files/{file-id}?media=meta`
- **설명**: {file-id} 로만 파일 조회합니다. 파일 다운로드시 응답의 driveId로 `GET /drive/v1/drives/{drive-id}/files/{file-id}?media=raw` API 를 사용 GET /drive/v1/files/{file-id}?media=raw 는 제공하지 않음

#### Request

- Parameters
    

```
  media=meta              /* meta */
```

- `media=meta` 는 파일의 meta 정보 (필수)

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "driveId": "",        "name": "",        "version": 1,        "createdAt": "",        "updatedAt": "",        "creator": {            "organizationMemberId": "1"        },        "lastUpdater": {            "organizationMemberId": "2",        },        "type": "file",                        /* folder, file */        "hasFolders": null,                    /* folder 가 아니므로, null */        "subType": "doc",                      /* folder(root, trash, users), file(etc, doc, photo, movie, music, zip) */        "mimeType": "",        "size": 123,                           /* folder 인 경우 size 는 null */        "annotations": {            "favorited": true,            "favoritedAt": ""        },        "parentFile": {                        /* 파일인 경우 parent 가 언제나 있음 */            "id": "",            "path": ""                         /* parent 의 full-path  */        }    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 409
- 500

## Drive > Drives > Files

### POST /drive/v1/drives/{drive-id}/files?parentId={}

- **Method**: `POST`
- **Path**: `/drive/v1/drives/{drive-id}/files?parentId={}`
- **설명**: 파일 1개를 업로드 함 `file-api.dooray.com` 에서 수행해야 함 특정 폴더 (parentId={id}) 에 업로드

#### Request

- Parameters
    

```
    parentId={}
```

- multipart/form upload
    
    - 업로드는 1개씩 진행해야 함

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "name": "",        "version": 1,        "revision": "",        "createdAt": "",        "updatedAt": "",        "creator": {            "organizationMemberId": "1"        },        "lastUpdater": {            "organizationMemberId": "2",        },        "type": "file",                        /* folder, file */        "hasFolders": null,                    /* folder 가 아니므로, null */        "subType": "doc",                      /* folder(root, trash, users), file(etc, doc, photo, movie, music, zip) */        "mimeType": "",        "size": 123,                           /* folder 인 경우 size 는 null */        "annotations": {            "favorited": true,            "favoritedAt": ""        },        "parentFile": {                        /* 파일인 경우 parent 가 언제나 있음 */            "id": "",            "path": ""        }    }}
```

#### HTTP Status

- 200
- 307 file-api.dooray.com 로 요청해야 할 것을 api.dooray.com 에 호출하면 307 응답이 나갑니다.
- 401
- 403
- 404
- 409
- 500

### GET /drive/v1/drives/{drive-id}/files

- **Method**: `GET`
- **Path**: `/drive/v1/drives/{drive-id}/files`
- **설명**: 설명 없음

#### Request

- Parameters
    

```
type=folder
subTypes=root,trash
parentId={}
page={}
size={}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "",        "driveId": "",        "name": "",        "version": 1,        "revision": "",        "createdAt": "",        "updatedAt": "",        "creator": {            "organizationMemberId": "1"        },        "lastUpdater": {            "organizationMemberId": "2",        },        "type": "folder",                       /* folder, file */        "hasFolders": true,        "subType": "root",                      /* folder(root, trash, users), file(etc, doc, photo, movie, music, zip) */        "mimeType": null,        "size": null,                           /* folder 인 경우 size 는 null */        "annotations": {            "favorited": false,            "favoritedAt": null        }    }, {        "id": "",        "name": "",        "version": 1,        "revision": "",        "createdAt": "",        "updatedAt": "",        "creator": {            "organizationMemberId": "1"        },        "lastUpdater": {            "organizationMemberId": "2",        },        "type": "folder",                      /* folder, file */        "hasFolders": false,                   /* trash 는 subfolder 가 없는 것으로 정의 함 언제나 false */        "subType": "trash",                    /* folder(root, trash, users), file(etc, doc, photo, movie, music, zip) */        "mimeType": null,        "size": null,                          /* folder 인 경우 size 는 null */        "annotations": {            "favorited": false,            "favoritedAt": null        }    }]}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### GET /drive/v1/drives/{drive-id}/files/{file-id}?media=meta

- **Method**: `GET`
- **Path**: `/drive/v1/drives/{drive-id}/files/{file-id}?media=meta`
- **설명**: 설명 없음

#### Request

- Parameters
    

```
  media=meta              /* raw, meta */
```

- `media=meta` 는 파일의 meta 정보

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "driveId": "",        "name": "",        "version": 1,        "revision": "",        "createdAt": "",        "updatedAt": "",        "creator": {            "organizationMemberId": "1"        },        "lastUpdater": {            "organizationMemberId": "2",        },        "type": "file",                        /* folder, file */        "hasFolders": null,                    /* folder 가 아니므로, null */        "subType": "doc",                      /* folder(root, trash, users), file(etc, doc, photo, movie, music, zip) */        "mimeType": "",        "size": 123,                           /* folder 인 경우 size 는 null */        "annotations": {            "favorited": true,            "favoritedAt": ""        },        "parentFile": {                        /* 파일인 경우 parent 가 언제나 있음 */            "id": "",            "path": ""                         /* parent 의 full-path  */        }    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### GET /drive/v1/drives/{drive-id}/files/{file-id}?media=raw

- **Method**: `GET`
- **Path**: `/drive/v1/drives/{drive-id}/files/{file-id}?media=raw`
- **설명**: 파일 1개 다운로드 file-api.dooray.com 사용해야 함 파일 관련 API는 다른 API와 동작과정이 다릅니다. 아래 가이드를 참고하시기 바랍니다.

#### Request

- Parameters
    

```
  media=raw                /* raw, meta */
```

- `media=raw` 는 실제 파일 다운로드

#### Response

- 실제 파일 다운로드

#### HTTP Status

- 200
- 307
- 401
- 403
- 404
- 500

### PUT /drive/v1/drives/{drive-id}/files/{file-id}?media=meta

- **Method**: `PUT`
- **Path**: `/drive/v1/drives/{drive-id}/files/{file-id}?media=meta`
- **설명**: 이름 변경

#### Request

- Body
    

```
{    "name": ""}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### PUT /drive/v1/drives/{drive-id}/files/{file-id}?media=raw

- **Method**: `PUT`
- **Path**: `/drive/v1/drives/{drive-id}/files/{file-id}?media=raw`
- **설명**: 파일 업데이트(새버전 업로드) multipart/form upload 업로드는 1개씩 진행해야 함

#### Request

없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "version": 1    }}
```

#### HTTP Status

- 200
- 307
- 401
- 403
- 404
- 409
- 500

### DELETE /drive/v1/drives/{drive-id}/files/{file-id}

- **Method**: `DELETE`
- **Path**: `/drive/v1/drives/{drive-id}/files/{file-id}`
- **설명**: 휴지통 폴더에 있는 파일을 영구삭제합니다. 파일을 휴지통 폴더로 이동하려면 아래 API를 이용합니다. POST /drive/v1/drives/{drive-id}/files/{file-id}/move

#### Request

없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403
- 500

### POST /drive/v1/drives/{drive-id}/files/{folder-id}/create-folder

- **Method**: `POST`
- **Path**: `/drive/v1/drives/{drive-id}/files/{folder-id}/create-folder`
- **설명**: 폴더 생성

#### Request

- Body
    

```
{    "name": ""}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 409
- 500

### POST /drive/v1/drives/{drive-id}/files/{file-id}/copy

- **Method**: `POST`
- **Path**: `/drive/v1/drives/{drive-id}/files/{file-id}/copy`
- **설명**: 파일 복사

#### Request

- Body
    

```
{    "destinationDriveId": "",    "destinationFileId": ""                 /* folder */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 409 copy 에서 409 나올 수 있는 지 코드 확인 필요
- 500

### POST /drive/v1/drives/{drive-id}/files/{file-id}/move

- **Method**: `POST`
- **Path**: `/drive/v1/drives/{drive-id}/files/{file-id}/move`
- **설명**: 파일 이동

#### Request

- Body
    

```
{    "destinationFileId": ""                 /* folder-id */}
```

휴지통으로 이동시

```
{    "destinationFileId": "trash"}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 409 move 에서 409 나올 수 있는 지 코드 확인 필요
- 500

## Drive > Drives > Files > SharedLinks

### POST /drive/v1/drives/{drive-id}/files/{file-id}/shared-links

- **Method**: `POST`
- **Path**: `/drive/v1/drives/{drive-id}/files/{file-id}/shared-links`
- **설명**: 공유링크 생성 파일공유링크는 프로젝트관리자와 생성자만 가능.

#### Request

```
    {        "scope": "memberAndGuestAndExternal",    /* member: 손님을 제외한 조직 내 사용자(멤버, 업무계정) 공유                                                    memberAndGuest: 조직 내 모든 사용자(멤버, 업무계정, 손님) 공유                                                    memberAndGuestAndExternal: 내,외부 상관없이 공유 */        "expiredAt": "2016-10-10T11:22:33+09:00"        /* null 불가능 */    }
```

#### Response

```
    {        "header": {            "isSuccessful": true,            "resultCode": 0,            "resultMessage": ""        },        "result": {            "id": "1"        }    }
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 500

### GET /drive/v1/drives/{drive-id}/files/{file-id}/shared-links

- **Method**: `GET`
- **Path**: `/drive/v1/drives/{drive-id}/files/{file-id}/shared-links`
- **설명**: 파일에 생성된 모든 공유링크 조회

#### Request

- Parameters:
    

```
    valid=true                  /* true: 유효한 링크, default | false: 만료된 링크 */
```

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "totalCount": "1",    "result": [{            "id": "1",            "sharedLink": "{url}",            "scope": "memberAndGuestAndExternal", /* member | memberAndGuest |  memberAndGuestAndExternal, */    }]}
```

- 요청자의 권한이 `project admin`이면 해당 파일에 생성된 링크 전체를 응답
    
- 그 외의 경우는 자신이 생성한 정보만 응답

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### GET /drive/v1/drives/{drive-id}/files/{file-id}/shared-links/{link-id}

- **Method**: `GET`
- **Path**: `/drive/v1/drives/{drive-id}/files/{file-id}/shared-links/{link-id}`
- **설명**: 특정 공유링크 조회

#### Request

- Parameters:
    
    - 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {            "id": "1",            "createdAt": "2016-04-19T16:27:00+09:00",            "expiredAt": "2016-05-19T16:27:00+09:00",            "creator": {                "organizationMemberId": "1"            },            "sharedLink": "{url}",            "scope": "memberAndGuestAndExternal", /* member | memberAndGuest |  memberAndGuestAndExternal, */    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### PUT /drive/v1/drives/{drive-id}/files/{file-id}/shared-links/{link-id}

- **Method**: `PUT`
- **Path**: `/drive/v1/drives/{drive-id}/files/{file-id}/shared-links/{link-id}`
- **설명**: 특정 공유링크 수정

#### Request

```
 {    "expiredAt": "2021-10-10T11:22:33+09:00",    "scope": "memberAndGuestAndExternal", /* member | memberAndGuest |  memberAndGuestAndExternal */}
```

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### DELETE /drive/v1/drives/{drive-id}/files/{file-id}/shared-links/{link-id}

- **Method**: `DELETE`
- **Path**: `/drive/v1/drives/{drive-id}/files/{file-id}/shared-links/{link-id}`
- **설명**: 특정 공유링크 삭제

#### Request

- 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

## Wiki > Pages

### GET /wiki/v1/wikis

- **Method**: `GET`
- **Path**: `/wiki/v1/wikis`
- **설명**: 접근 가능한 위키 목록

#### Request

- Parameters:
    

```
  page={}       /* 페이지번호(0 base), Default value : 0 */
  size={}       /* 페이지사이즈, Default value : 20 */
```

#### Response

```
{  "header": {    "isSuccessful": true,    "resultCode": 0,    "resultMessage": "Success"  },  "result": [      {        "id": "100",        "project": {            "id": "10"        },        "name": "Dooray-공지사항",        "type": "public",        "scope": "public",        "home": {          "pageId": "1001"        }      }    ],    "totalCount": 1}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### GET /wiki/v1/pages/{page-id}

- **Method**: `GET`
- **Path**: `/wiki/v1/pages/{page-id}`
- **설명**: 조회 가능한 위키 페이지{page-id} 상세 조회

#### Request

- path: {page-id} - 위키 페이지 id

#### Response

```
{    "header": {        "isSuccessful": true,        "resultMessage": "",        "resultCode": 0    },    "result": {        "id": "100",        "wikiId": "1",        "version": "2",        "parentPageId": "10",        "subject": "공지사항",        "body": {            "mimeType": "text/x-markdown",          /* text/x-markdown */            "content": "위키 본문 내용"        },        "root": true,        "createdAt": "2023-04-21T15:47:14+09:00",        "updatedAt": "2023-09-14T12:26:19+09:00",        "creator": {            "type": "member",            "member": {                "organizationMemberId": "3521165460461543659"            }        },        "referrers": [                           /* 참조자 */            {                "type": "member",                "member": {                    "organizationMemberId": ""                }            }        ],        "files": [{            "id": "3751642702429982329",            "name": "test.xlsx",            "size": 5167119,            "attachFileId": "3751642694059202495"        }],        "images": [{  // 인라인 이미지 파일 목록            "id": "4071828729722696495",            "name": "Inline-image-2025-06-02 15.03.20.400.png",            "size": 52911,            "attachFileId": "3627153387907672202"        }]    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### POST /wiki/v1/wikis/{wiki-id}/pages

- **Method**: `POST`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages`
- **설명**: 위키 페이지 생성

#### Request

- Header
    

```
    Content-Type: application/json
```

- Body
    

```
{    "parentPageId": "{parentPageId}",       /* wiki 부모 페이지를 지정 */    "subject": "두레이 사용법",    "body": {        "mimeType": "text/x-markdown",      /* text/x-markdown */        "content": "위키 본문 내용"    },    "attachFileIds": [ "{attachFileId}" ],    "referrers": [                           /* 참조자 설정 */        {            "type": "member",            "member": {                "organizationMemberId": ""            }        }    ]}
```

- 본문은 markdown 형식으로 처리됩니다.
    
- referrers 필드는 위키의 참조자를 설정합니다.
    
    - type 필드는 member 고정값 입니다.

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "Success"    },    "result": {        "id": "100",        "wikiId": "1",        "parentPageId": "10",        "version": 2    }}
```

#### HTTP Status

- 200
- 201
- 401
- 403
- 404
- 409
- 415
- 500

### GET /wiki/v1/wikis/{wiki-id}/pages

- **Method**: `GET`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages`
- **설명**: 위키 페이지들 한 depth(sibling) 페이지들 조회

#### Request

- Parameters
    

```
  parentPageId={}               /* 상위 페이지 아이디(null 이면 최상위 페이지들 조회) */
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "Success"    },    "result": [{        "id": "100",        "wikiId": "1",        "version": "2",        "parentPageId": "10",        "subject": "공지사항",        "root": true,        "creator": {            "type": "member",            "member": {                "organizationMemberId": "2139624229289676300"            }        }    }]}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### GET /wiki/v1/wikis/{wiki-id}/pages/{page-id}

- **Method**: `GET`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}`
- **설명**: 위키 페이지 1개를 응답

#### Request

없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "Success"    },    "result": {        "id": "100",        "wikiId": "1",        "version": "2",        "parentPageId": "10",        "subject": "공지사항",        "body": {            "mimeType": "text/x-markdown",          /* text/x-markdown */            "content": "위키 본문 내용"        },        "root": true,        "createdAt": "2019-08-08T16:58:27+09:00",        "creator": {            "type": "member",            "member": {                "organizationMemberId": "2139624229289676300",            }        },        "updatedAt": "2019-08-08T16:58:27+09:00",        "referrers": [                           /* 참조자 */            {                "type": "member",                "member": {                    "organizationMemberId": ""                }            }        ],        "files": [{  // 첨부 파일 목록            "id": "4071828729722696495",            "name": "test.xlsx",            "size": 52911        }],        "images": [{  // 인라인 이미지 파일 목록            "id": "4071828729722696495",            "name": "Inline-image-2025-06-02 15.03.20.400.png",            "size": 52911        }]    }}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 409
- 500

### PUT /wiki/v1/wikis/{wiki-id}/pages/{page-id}

- **Method**: `PUT`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}`
- **설명**: 위키 페이지 1건 제목+본문 수정

#### Request

- Body
    

```
{    "subject": "두레이 사용법",    "body": {        "mimeType": "text/x-markdown",          /* text/x-markdown */        "content": "위키 본문 내용 블라블라..."    },    "referrers": [                           /* 참조자 설정 */        {            "type": "member",            "member": {                "organizationMemberId": ""            }        }    ]}
```

- referrers 필드는 위키의 참조자를 설정합니다.
    
    - type 필드는 member 고정값 입니다.
        
    - 기존의 참조자는 모두 지워지고 입력된 참조자로 덮어씁니다.
        
    - 필드값이 null이면, 기존의 참조자는 모두 지워집니다.

#### Response

없음

#### HTTP Status

- 200
- 401
- 403
- 404
- 409
- 500

### PUT /wiki/v1/wikis/{wiki-id}/pages/{page-id}/title

- **Method**: `PUT`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}/title`
- **설명**: 위키 페이지 1건 제목 수정

#### Request

- Body
    

```
{    "subject": "두레이 사용법"}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "Success"    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 409 제목이 겹치는 경우
- 500

### PUT /wiki/v1/wikis/{wiki-id}/pages/{page-id}/content

- **Method**: `PUT`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}/content`
- **설명**: 위키 페이지 1건 내용 수정

#### Request

- Body
    

```
{    "body": {        "mimeType": "text/x-markdown",          /* text/x-markdown */        "content": "위키 본문 내용"    }}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "Success"    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

### PUT /wiki/v1/wikis/{wiki-id}/pages/{page-id}/referrers

- **Method**: `PUT`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}/referrers`
- **설명**: page-id에 해당하는 wiki의 참조자를 업데이트 합니다.

#### Request

- Body
    

```
{  "referrers": [    {      "type": "member",      "member": {        "organizationMemberId": "3021133863024909194"      }    }  ]}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "Success"    },    "result": null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### POST /wiki/v1/wikis/{wiki-id}/pages/{page-id}/move

- **Method**: `POST`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}/move`
- **설명**: 위키 페이지의 순서를 변경하거나, 다른 위키 또는 다른 부모 페이지의 하위로 이동합니다. 하위 페이지까지 함께 이동할지 여부를 선택할 수 있습니다.

#### Request

- Path
    
    - {wiki-id} - 이동시킬 페이지가 속한 위키 id
        
    - {page-id} - 이동시킬 위키 페이지 id
        
- Body
    

```
{    "targetWikiId": "",       /* 이동 대상 위키 id (옵션)*/    "targetParentPageId": "", /* 이동 대상 부모 페이지 id (필수) */    "withChildren": true,                        /* 하위 페이지까지 함께 이동 여부 (default: true) */    "beforePageId": ""        /* 이 페이지 바로 뒤에 위치시킴 (옵션) */}
```

필드 설명

- beforePageId - 정렬 기준 이전 페이지 아이디. null이면 정렬 변경 없음. 0이면 맨 앞으로 이동

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "Success"    },    "result": null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### DELETE /wiki/v1/wikis/{wiki-id}/pages/{page-id}

- **Method**: `DELETE`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}`
- **설명**: 위키 페이지 1건을 삭제합니다.

#### Request

- Path
    
    - {wiki-id} - 삭제할 페이지가 속한 위키 id
        
    - {page-id} - 삭제할 위키 페이지 id

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "Success"    },    "result": null}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

## Wiki > Pages > Comments

### POST /wiki/v1/wikis/{wiki-id}/pages/{page-id}/comments

- **Method**: `POST`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}/comments`
- **설명**: `{pageId}` 에 해당하는 위키 페이지에 댓글을 추가합니다. content 형식은 `text/x-markdown`(마크다운) 형식만 제공합니다.

#### Request

- Body
    

```
{    "body": {        "content": "댓글 내용 작성"    }}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": {        "id": "3972742540415907781" // 생성한 위키 댓글의 두레이 ID    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### GET /wiki/v1/wikis/{wiki-id}/pages/{page-id}/comments

- **Method**: `GET`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}/comments`
- **설명**: 댓글 목록을 조회합니다. 최신순으로 응답합니다. 0 page에 첫번째 원소가 가장 최신의 댓글

#### Request

- parameter
    

```
size={}             /* 기본값: 20, 최대값: 100*/
page={}             /* 기본값: 0 */
```

- Body
    

없음

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": [ // 배열        {            "id": "3950295078642684620", // 위키 댓글 두레이 ID            "page": {                "id": "3521165468947041024" // 위키 페이지 두레이 ID            },            "createdAt": "2024-12-03T17:51:10+09:00", // 위키 댓글 생성일자 ISO8601 형식            "modifiedAt": "2024-12-03T17:51:10+09:00", // 위키 댓글 생성일자 ISO8601 형식            "creator": {                "type": "member", // member 고정                "member": {                     "organizationMemberId": "3521165460461543659", // 댓글 생성자의 두레이 ID                    "name": "두레이" // 댓글 생성자 이름                }            },            "body": {                "mimeType": "text/x-markdown", // 고정 댓글 본문 형식 text/x-markdown                "content": "hello" // 댓글 본문            }        }        //, ...    ],    "totalCount": 27 // 댓글 총 개수}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### GET /wiki/v1/wikis/{wiki-id}/pages/{page-id}/comments/{comment-id}

- **Method**: `GET`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}/comments/{comment-id}`
- **설명**: 설명 없음

#### Request

- Body
    

없음

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": { // 오브젝트        "id": "3950295078642684620", // 위키 댓글 두레이 ID        "page": {            "id": "3521165468947041024" // 위키 페이지 두레이 ID        },        "createdAt": "2024-12-03T17:51:10+09:00", // 위키 댓글 생성일자 ISO8601 형식        "modifiedAt": "2024-12-03T17:51:10+09:00", // 위키 댓글 생성일자 ISO8601 형식        "creator": {            "type": "member", // member 고정            "member": {                 "organizationMemberId": "3521165460461543659", // 댓글 생성자의 두레이 ID                "name": "두레이" // 댓글 생성자 이름            }        },        "body": {            "mimeType": "text/x-markdown", // 고정 댓글 본문 형식 text/x-markdown            "content": "hello" // 댓글 본문        }    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### PUT /wiki/v1/wikis/{wiki-id}/pages/{page-id}/comments/{comment-id}

- **Method**: `PUT`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}/comments/{comment-id}`
- **설명**: `commentId` 에 해당하는 댓글 내용 변경

#### Request

- Body
    

```
{    "body": {        "content": "댓글 내용 작성"    }}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### DELETE /wiki/v1/wikis/{wiki-id}/pages/{page-id}/comments/{comment-id}

- **Method**: `DELETE`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}/comments/{comment-id}`
- **설명**: `commentId`에 해당하는 댓글 삭제

#### Request

- Body
    

없음

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

## Wiki > Pages > SharedLinks

### GET /wiki/v1/wikis/{wiki-id}/pages/{page-id}/shared-links

- **Method**: `GET`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}/shared-links`
- **설명**: 위키 페이지의 공유 링크 목록을 조회합니다.

#### Request

- parameter
    

```
    size={}             /* 기본값: 20, 최대값: 200 */
    page={}             /* 기본값: 0 */
    valid=true/false    /* 기본값: true */
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": [        {            "id": "4137990094391229247",            "sharedLink": "https://...dooray.com/share/pages/Bs2yH2dMQFCDieisu3A8Ag",            "scope": "member", /* member | memberAndGuest |  memberAndGuestAndExternal */            "includeDescendants": true // true - 하위 페이지 포함 공유, false - 본 페이지만 공유        }    ],    "totalCount": 1}
```

#### HTTP Status

- 200
- 401
- 403
- 404
- 500

## Wiki > Attach Files

### GET /wiki/v1/wikis/{wiki-id}/attachFiles/{attach-file-id}

- **Method**: `GET`
- **Path**: `/wiki/v1/wikis/{wiki-id}/attachFiles/{attach-file-id}`
- **설명**: {attach-file-id} 에 해당하는 파일 다운로드 파일 관련 API는 다른 API와 동작과정이 다릅니다. 아래 가이드를 참고하시기 바랍니다. [참고 가이드](https://helpdesk.dooray.com/share/pages/9wWo-xwiR66BO5LGshgVTg/3817617091196252578)

#### Request

- Body
    

없음

#### Response

- 파일 다운로드
    
- HTTP 상태 코드
    
    - 200
        
    - 307
        
    - 401
        
    - 403
        
    - 404 wiki-id, attach-file-id 가 존재하지 않는 경우
        
    - 500

#### HTTP Status

- 원문에 별도 명시 없음

## Wiki > Pages > Files

### POST /wiki/v1/wikis/{wiki-id}/pages/{page-id}/files

- **Method**: `POST`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}/files`
- **설명**: 이미 생성되어 있는 페이지에 연결되는 파일 1개 올림 파일 관련 API는 다른 API와 동작과정이 다릅니다. 아래 가이드를 참고하시기 바랍니다. [참고 가이드](https://helpdesk.dooray.com/share/pages/9wWo-xwiR66BO5LGshgVTg/3817617091196252578)

#### Request

- header
    
    - Content-Type: multipart/form-data
        
- body
    

```
    type=general            /* form-data 내에 포함되어야 함. general | inline_image */
    file                    /* file content */
```

- form-data 필드 순서가 중요합니다. 반드시 `type` 필드를 먼저 보내고, 그 다음에 `file` 필드를 보내야 정상 동작합니다.
    
- `type` 종류
    
    - `general` - 일반 첨부 파일
        
    - `inline_image` - 위키 페이지 본문에 삽입할 인라인 이미지
        
        - 업로드 후 응답의 `$.result.name` 과 `$.result.attachFileId` 를 사용하여 위키 페이지 본문 내에 다음과 같이 이미지를 삽입할 수 있습니다.
            
        
        ```
        ![{$.result.name}](/wikis/{wiki-id}/files/{$.result.attachFileId})
        
        e.g.) ![image.png](/share/tree/9wWo-xwiR66BO5LGshgVTg/pages/2939987647631384419/attach-files/4332191948198981118)
        ```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "2541304532468051951",        "attachFileId": "2541304532468051951",        "name": "jwt-handbook-v0_14_1.pdf",        "mimeType": "application/pdf",        "type": "general",        "size": 1728914,        "createdAt": "2019-08-08T16:58:27+09:00"    }}
```

#### HTTP Status

- 201
- 307
- 400
- 401
- 403
- 404
- 500

### GET /wiki/v1/wikis/{wiki-id}/pages/{page-id}/files/{file-id}

- **Method**: `GET`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}/files/{file-id}`
- **설명**: 페이지에 첨부되어 있는 파일 다운로드 파일 관련 API는 다른 API와 동작과정이 다릅니다. 아래 가이드를 참고하시기 바랍니다. [참고 가이드](https://helpdesk.dooray.com/share/pages/9wWo-xwiR66BO5LGshgVTg/3817617091196252578)

#### Request

- Body
    

없음

#### Response

- 파일 다운로드
    
- HTTP 상태 코드
    
    - 200
        
    - 307
        
    - 401
        
    - 403
        
    - 404 wiki-id, file-id 가 존재하지 않는 경우
        
    - 500

#### HTTP Status

- 원문에 별도 명시 없음

### DELETE /wiki/v1/wikis/{wiki-id}/pages/{page-id}/files/{file-id}

- **Method**: `DELETE`
- **Path**: `/wiki/v1/wikis/{wiki-id}/pages/{page-id}/files/{file-id}`
- **설명**: 페이지에 첨부되어 있는 파일 삭제 `{file-id}` 는 [페이지 상세 조회 API](https://helpdesk.dooray.com/share/pages/9wWo-xwiR66BO5LGshgVTg/2939987647631384419#GET-%2Fwiki%2Fv1%2Fwikis%2F%7Bwiki-id%7D%2Fpages%2F%7BpageId%7D)(GET /wiki/v1/wikis/{wiki-id}/pages/{page-id})의 응답 중 `$.result.files[].id` 혹은 `$.result.images[].id` 에 해당하는 값을 넣어 요청할 수 있습니다.

#### Request

- Body
    

없음

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": null}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404 wiki-id, file-id 가 존재하지 않는 경우
- 500

## Wiki > Files

### POST /wiki/v1/wikis/{wiki-id}/files

- **Method**: `POST`
- **Path**: `/wiki/v1/wikis/{wiki-id}/files`
- **설명**: 파일 1개 올림 파일 관련 API는 다른 API와 동작과정이 다릅니다. 아래 가이드를 참고하시기 바랍니다. [참고 가이드](https://helpdesk.dooray.com/share/pages/9wWo-xwiR66BO5LGshgVTg/3817617091196252578)

#### Request

- header
    
    - Content-Type: multipart/form-data
        
- body
    

```
    type=general            /* form-data 내에 포함되어야 함 */
    file                    /* file content */
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "2541304532468051951",        "attachFileId": "2541304532468051951",        "name": "jwt-handbook-v0_14_1.pdf",        "mimeType": "application/pdf",        "type": "general",        "size": 1728914,        "createdAt": "2019-08-08T16:58:27+09:00"    }}
```

#### HTTP Status

- 201
- 307
- 400
- 401
- 403
- 404
- 500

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

## Reservation > Resources

### GET /reservation/v1/resources

- **Method**: `GET`
- **Path**: `/reservation/v1/resources`
- **설명**: 사용 권한과 관계없이 '사용함' 상태의 자원 목록을 제공합니다. (기본 페이지 사이즈: 20) 해당 api는 자원예약 관리자용 입니다.

#### Request

- Parameters
    

```
    resourceCategoryId={}       /* 필수값 아님 */
```

`resourceCategoryId`값은 자원 유형 조회 api로 확인할 수 있습니다.

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "totalCount": "1",    "result": [{        "id": "3",        "name": "회의실 4-0",        "use": true    }]}
```

#### HTTP Status

- 200
- 400
- 401
- 500

### GET /reservation/v1/resources/{resource-id}

- **Method**: `GET`
- **Path**: `/reservation/v1/resources/{resource-id}`
- **설명**: 자원 단건 조회

#### Request

없음

#### Response

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": {        "id": "1",        "resourceCategory": {                             /* 리소스 카테고리(공간, 사무기기, 휴대폰, 차량)의 Id */          "id": ""        },                                "name": "갤럭시",                                   /* 자원 명 */        "description": "갤럭시",                            /* 자원 설명 */        "use": true,                                      /* 사용 여부 true 사용자가 예약 가능함. */        "displayOrder": 1,        "users": {                                        /* 사용 권한 */            "users": [                                    /* 자원을 사용할 수 있는 멤버 혹은 부서 */                {                    "type": "department",                 /* 타입 - department, member */                    "department": {                        "departmentId": ""                /* 부서 Id */                    }                },                {                    "type": "member",                    "member": {                        "organizationMemberId": ""        /* 멤버 Id */                    }                }              ],              "managers": [                               /* 자원을 수정할 수 있는 멤버 정보 */                  {                      "type": "member",                   /* 타입 - department, member */                      "member": {                          "organizationMemberId": ""                      }                  }              ]        },        "useAdvanceReservationDays": false,               /* 사전 예약 가능일 사용 여부 */        "advanceReservationDays": 30,                     /* 사전 예약 가능일 */        "reservationUnit": "hourDay",                     /* 예약 단위 - hourDay(시간단위/일단위), hour(시간단위), day(일단위)*/        "operatingHoursOpen": "00:00",                    /* 사용 가능 시작 시간 */        "operatingHoursClose": "23:59",                   /* 사용 가능 끝 시간 */        "operatingHoursTimezoneName": "Asia/Seoul",       /* 기준시 */        "repeatable": true,                               /* 반복 예약 사용 */        "useApproval": false,                             /* 사용 승인 */        "maxRepeatYear": 1,                               /* 반복 예약 최대 기간 */        "detail": { // 아래 Detail 블록 항목 참고        }    }}
```

##### Detail 블록

- detail 블록은 resourceCategoryId의 유형에 따라 결정됩니다.
    
    - meetingRoom - 공간
        
    - oa - 사무기기
        
    - mobile - 휴대폰
        
    - vehicle - 차량
        
- meetingRoom
    

```
{    "detail":{        "resourceCategoryType": "meetingRoom",   // (필수) 공간        "meetingRoom": {            "meetingRoomType": "meetingRoom",    // (필수) meetingRoom(회의실), recordingRoom(음향시설)            "capacity": 10,                      // 회의실 인원 수             "presentationAvailable": true,       // PT 가능 여부            "mobilePresentationAvailable": true, // 모바일 PT 가능 여부            "conferencingAvailable": true        // 화상회의 가능 여부         }    }}
```

- oa
    

```
{    "detail": {        "resourceCategoryType": "oa",           // 사무장비        "oa": {            "deviceType": "desktop",            // desktop, laptop, monitor, projector, camera, camcorder, others            "manufacturer": "제조사",             // 제조사            "serialNumber": "일련번호",            // 일련 번호            "deviceDescription": "기타"          // 장비 설명        }    }}
```

- mobile
    

```
{    "detail": {                                         "resourceCategoryType": "mobile",       // 모바일 기기        "mobile": {            "osType": "ios",                    // ios, android            "manufacturer": "제조사",             // 제조사            "osVersion": "OS 버전",              // os 버전            "serialNumber": "일련번호",           // 일련번호            "managementNumber": "자산번호",       // 자산번호            "deviceDescription": "기타"          // 장비 설명        }    }}
```

- vehicle
    

```
{    "detail": {        "resourceCategoryType": "vehicle",        // 차량        "vehicle": {            "vehicleType": "compactCar",          // compactCar-소형, mediumSedan-준/중형, fullSizeSedan-대형            "capacity": 4,                        // 승차 인원            "licensePlateNumber": "차랑번호",       // 차량번호            "serialNumber": "일련번호",             // 일련번호            "managementNumber": "자산번호",         // 자산번호            "deviceDescription": "기타"            // 장비 설명        }    }}
```

#### HTTP Status

- 원문에 별도 명시 없음

### GET /reservation/v1/reservable-resources

- **Method**: `GET`
- **Path**: `/reservation/v1/reservable-resources`
- **설명**: 예약 가능한 자원을 조회합니다.

#### Request

- Parameters
    

```
resourceCategoryId={}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": [        {            "id": "3797903366225868327",            "name": "PC",            "use": true        }    ],    "totalCount": 1}
```

#### HTTP Status

- 200
- 400
- 401
- 500

## Reservation > Resource Reservations

### GET /reservation/v1/resource-reservations

- **Method**: `GET`
- **Path**: `/reservation/v1/resource-reservations`
- **설명**: 선택한 자원의 예약정보 제공 (선택된 resource, 시간에 맞게 필터)

#### Request

- Parameters
    

```
    size={}             /* 기본값: 20, 최대값: 20 */
    page={}             /* 기본값: 0 */
    timeMin={}          /* 필수필드 ISO8601 형식 예) 2022-06-01T00:00:00+09:00 */
    timeMax={}          /* 필수필드 ISO8601 형식 예) 2022-06-02T00:00:00+09:00 */
    resourceIds={},{}   /* 선택필드 값이 없는 경우 전체 resource 에 대해 응답 */
```

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "totalCount": "1",    "result": [{        "id": "7",        "resource": {            "id": "5",            "name": "회의실 4-0",            "operationHour": {                "open": "00:00",                "close": "23:59",                "timezone": "Asia/Seoul"            }        },        "subject": "주간회의 (Weekly Meeting)",       /* 내용 (예약명/내용, 일정 제목) */        "startedAt": "2021-06-16T15:30:00+09:00",     /* 시작 시간 */        "endedAt": "2021-06-16T16:30:00+09:00",       /* 종료 시간 */        "wholeDayFlag": false,        "users": {            "from": {                                 /* 예약자 */                "type": "member",                "member": {                    "organizationMemberId": "1",                    "name":""                }            }        }    }]}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 500

### POST /reservation/v1/resource-reservations

- **Method**: `POST`
- **Path**: `/reservation/v1/resource-reservations`
- **설명**: 자원 예약 하기

#### Request

- Body
    

```
{    "resourceId": "3464559076075555811",    "recurrenceRule": {                           // 반복 규칙        "frequency": "weekly",                    // 주간 - daily(일), weekly (주), monthly(월), 년(yearly)        "interval": 1,                            // 빈도 횟수        "until": "2023-01-26T21:30:00+09:00",     // 반복 설정 종료 시간        "byday":"",                               // 요일 목록 - SU, MO, TU, WE, TH, FR, ST, 1MO, 2TU, -1WE, -2TH etc.        "bymonthday":"",                          // 일 목록 - 1 ~ 31        "bymonth":"",                             // 월 목록 - 1 ~ 12        "timezoneName":"Asia/Seoul"    },    "subject": "test2",    "alarms": [                                   // 예약 10분 전 메일 알림        {            "action": "mail",                     // mail 고정            "trigger": "TRIGGER:-PT10M"        }    ],    "class": "public",    "startedAt": "2023-02-06T21:30:00+09:00",    "endedAt": "2023-02-06T22:00:00+09:00",    "wholeDayFlag": false}
```

- recurrenceRule(반복 예약 규칙) 예시
    

1(interval)일 마다(매일) 18시 예약

```
{    "recurrenceRule": {        "frequency": "daily",        "interval": 1,        "startedAt": "2023-02-08T03:30:00+09:00",        "until": "2023-02-25T18:30:00+09:00",        "timezoneName": "Asia/Seoul"    }}
```

2(interval)주 마다 금요일, 토요일 14시 예약

```
{    "recurrenceRule": {        "frequency": "weekly",        "interval": 2,        "startedAt": "2023-02-08T03:30:00+09:00",        "until": "2023-02-25T14:30:00+09:00",        "byday": "FR,SA",        "timezoneName": "Asia/Seoul"    }}
```

매월 23일 마다 오전 3시 예약

```
{    "recurrenceRule": {        "frequency": "monthly",        "interval": 1,        "startedAt": "2023-02-08T03:30:00+09:00",        "until": "2023-10-25T14:30:00+09:00",        "bymonthday": 23,        "timezoneName": "Asia/Seoul"    }}
```

#### response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "masterResourceReservationId": "" // 예약은 반복될 수 있어 원본 아이디가 있습니다. 전체 수정, 부분 수정(부분 수정이나, 이 예약만 수정시 필요)    }}
```

- masterResourceReservationId는 원본 예약의 id입니다.

#### Response

없음

#### HTTP Status

- 원문에 별도 명시 없음

### GET /reservation/v1/resource-reservations/{resource-reservation-id}

- **Method**: `GET`
- **Path**: `/reservation/v1/resource-reservations/{resource-reservation-id}`
- **설명**: {resource-reservation-id}는 `GET /reservation/v1/resource-reservations` API를 조회하여 알 수 있습니다. url example) '[https://api.dooray.com/reservation/v1/resource-reservations/3464565902183898633](https://api.dooray.com/reservation/v1/resource-reservations/3464565902183898633)'

#### Request

- 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "7",        "resource": {            "id": "5",            "name": "회의실 4-0",            "operationHour": {                "open": "00:00",                "close": "23:59",                "timezone": "Asia/Seoul"            }        },        "subject": "주간회의 (Weekly Meeting)",       /* 내용 (예약명/내용, 일정 제목) */        "startedAt": "2021-06-16T15:30:00+09:00",     /* 시작 시간 */        "endedAt": "2021-06-16T16:30:00+09:00",       /* 종료 시간 */        "wholeDayFlag": false,        "users": {            "from": {                                 /* 예약자 */                "type": "member",                "member": {                    "organizationMemberId": "1",                    "name":""                },                "departments": [{                     /* 부서정보 */                    "id": "",                    "externalKey": "",                    "name": ""                }]            }        }    }}
```

#### HTTP Status

- 200
- 400
- 401
- 403
- 404
- 500

### PUT /reservation/v1/resource-reservations/{resource-reservation-id}

- **Method**: `PUT`
- **Path**: `/reservation/v1/resource-reservations/{resource-reservation-id}`
- **설명**: 자원 예약 내용을 수정합니다. #### request body

#### Request

없음

#### Response

없음

#### HTTP Status

- 원문에 별도 명시 없음

### DELETE /reservation/v1/resource-reservations/{resource-reservation-id}

- **Method**: `DELETE`
- **Path**: `/reservation/v1/resource-reservations/{resource-reservation-id}`
- **설명**: 자원 예약 삭제 #### request 반복 예약이 설정되어 있는 자원 예약을 삭제하는 경우

#### Request

없음

#### Response

없음

#### HTTP Status

- 원문에 별도 명시 없음

## Contact > Contacts

### GET /contacts/v1/contacts

- **Method**: `GET`
- **Path**: `/contacts/v1/contacts`
- **설명**: 내 주소록 목록 조회

#### Request

- Parameters
    

```
page=0        // 기본값 0
size=20       // 기본값 20
```

#### Response

```
{
    "header": {
        "isSuccessful": true,
        "resultMessage": "",
        "resultCode": 0
    },
    "result": [
        {
            "id": "3742225405315792781",
            "name": "admin",
            "nickname": "admin",
            "photo": "",
            "jobTitle": "",
            "company": "example",
            "department": "example",
            "note": "",
            "created": "",
            "updated": "",
            "emails": [
                {
                    "emailAddress": "admin@example.dooray.com",
                    "default": true,
                    "typeName": "office",
                    "type": "office"
                }
            ],
            "phones": [
                {
                    "countryCode": "+82",
                    "number": "010-0000-0000",
                    "numberWithCountryCode": "+82 010-0000-0000",
                    "default": true,
                    "typeName": "mobile",
                    "type": "mobile"
                }
            ],
            "anniversaries": [
                {
                    "value": "2025-10-21",
                    "calendarType": "gregorian",
                    "typeName": "anniversary",
                    "type": "anniversary"
                },
                {
                    "value": "2025-10-20",
                    "calendarType": "gregorian",
                    "typeName": "birthday",
                    "type": "birthday"
                }
            ],
            "socialMedia": [
                {
                    "value": "line-account",
                    "typeName": "line",
                    "type": "line"
                }
            ],
            "urls": [
                {
                    "value": "https://home-page.com",
                    "typeName": "homepage",
                    "type": "homepage"
                }
            ]
        }
        , ...
    ],
    "totalCount": 5
}
```

#### HTTP Status

- 원문에 별도 명시 없음

### GET /contacts/v1/contacts/{contact-id}

- **Method**: `GET`
- **Path**: `/contacts/v1/contacts/{contact-id}`
- **설명**: 내 주소록 단건 조회

#### Request

- Path Variable
    
    - contact-id
        
        - 목록 조회 API 혹은 내 주소록 검색 API 응답으로 확인

#### Response

```
{
    "header": {
        "isSuccessful": true,
        "resultMessage": "",
        "resultCode": 0
    },
    "result": {
        "id": "3742225405315792781",
        "name": "admin",
        "nickname": "admin",
        "photo": "",
        "jobTitle": "",
        "company": "example",
        "department": "example",
        "note": "",
        "created": "",
        "updated": "",
        "emails": [
            {
                "emailAddress": "admin@example.dooray.com",
                "default": true,
                "typeName": "office",
                "type": "office"
            }
        ],
        "phones": [
            {
                "countryCode": "+82",
                "number": "010-0000-0000",
                "numberWithCountryCode": "+82 010-0000-0000",
                "default": true,
                "typeName": "mobile",
                "type": "mobile"
            }
        ],
        "anniversaries": [
            {
                "value": "2025-10-21",
                "calendarType": "gregorian",
                "typeName": "anniversary",
                "type": "anniversary"
            },
            {
                "value": "2025-10-20",
                "calendarType": "gregorian",
                "typeName": "birthday",
                "type": "birthday"
            }
        ],
        "socialMedia": [
            {
                "value": "line-account",
                "typeName": "line",
                "type": "line"
            }
        ],
        "urls": [
            {
                "value": "https://home-page.com",
                "typeName": "homepage",
                "type": "homepage"
            }
        ]
    }
}
```

#### HTTP Status

- 원문에 별도 명시 없음

### POST /contacts/v1/contacts/search

- **Method**: `POST`
- **Path**: `/contacts/v1/contacts/search`
- **설명**: 내 연락처 내의 정보만 검색할 수 있습니다.

#### Request

Request Body

```
{
    "all": ["test"] // 검색어
}
```

#### Response

```
{
    "header": {
        "isSuccessful": true,
        "resultMessage": "",
        "resultCode": 0
    },
    "result": [
        {
            "id": "4171279934961346616",       // 주소록 아이디 contact-id
            "type": "contact",                 // 주소록 type
            "name": "홍길동",                    
            "nickname": "의적",                 
            "company": "활빈당",                
            "department": "돌격부서",
            "jobTitle": "두목",
            "emailAddress": "hongildong@example.com",
            "profileImage": "" 
        }
    ],
    "totalCount": 1
}
```

#### HTTP Status

- 원문에 별도 명시 없음
