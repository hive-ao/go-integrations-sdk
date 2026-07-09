# Dooray Admin API 정리본

원본 Markdown 스펙을 문서형으로 재정리하고, 엔드포인트별 포맷을 `Method / Path / 설명 / Request / Response / HTTP Status`로 통일한 문서입니다.

## 목차

- [기본 정보](#기본-정보)
- [Email-Addresses](#email-addresses)
- [MailDomains](#maildomains)
- [Organizations](#organizations)
- [Organizations > Domains](#organizations->-domains)
- [Organizations > Departments](#organizations->-departments)
- [Organizations > Services > Member ACL](#organizations->-services->-member-acl)
- [Organizations > Services > IP ACL](#organizations->-services->-ip-acl)
- [Members](#members)
- [Members > MailDrafts](#members->-maildrafts)
- [Members > Settings](#members->-settings)
- [Members > MessengerSettings](#members->-messengersettings)
- [Members > Departments](#members->-departments)
- [Members > Counts](#members->-counts)
- [Members > EmailAddresses](#members->-emailaddresses)
- [Members > EmailForwards](#members->-emailforwards)
- [Members > ApiKeys](#members->-apikeys)
- [EmailForwards](#emailforwards)
- [ForwardOnlyMembers](#forwardonlymembers)
- [DepartmentMembers](#departmentmembers)
- [DistributionList](#distributionlist)
- [Departments](#departments)
- [Departments > Members](#departments->-members)
- [JobPosition (직책)](#jobposition-직책)
- [JobRank (직위/직급)](#jobrank-직위직급)
- [Metering > Members](#metering->-members)
- [Meetings](#meetings)
- [MailRelayRules](#mailrelayrules)
- [Services > Mail](#services->-mail)
- [Services > Contacts](#services->-contacts)
- [Services > Project](#services->-project)
- [Services > Task](#services->-task)
- [Services > Calendar](#services->-calendar)
- [Services > Reservation](#services->-reservation)
- [Services > Board](#services->-board)
- [Settings](#settings)
- [EmploymentType](#employmenttype)
- [mfa-disabled-members](#mfa-disabled-members)
- [Workplace (근무지)](#workplace-근무지)
- [AI Licenses](#ai-licenses)

## 기본 정보

# 기본

- 민간 클라우드
    
    - [https://admin-api.dooray.com](https://admin-api.dooray.com/)
        
- 공공 클라우드
    
    - [https://admin-api.gov-dooray.com](https://admin-api.gov-dooray.com/)
        
- 공공 업무망 클라우드
    
    - [https://admin-api.gov-dooray.co.kr](https://admin-api.gov-dooray.co.kr/)
        
- 금융 클라우드
    
    - [https://admin-api.dooray.co.kr](https://admin-api.dooray.co.kr/)
        
    - ‼️금융 클라우드의 경우 TLS 1.3 버전부터 지원합니다.
        

보안 위험성으로 인해 TLS 1.0, 1.1 버전 지원을 중단합니다.  
따라서, Dooray-API를 사용하실 때에는 TLS 1.2 이상 버전으로 요청해주셔야 정상 이용 가능합니다.  
금융 클라우드의 경우 TLS 1.3 버전부터 지원합니다.  
[TLS version upgrade 조치 방법 안내](https://helpdesk.dooray.com/share/pages/9wWo-xwiR66BO5LGshgVTg/3647121172310772633)

### API 인증 토큰 발급 과정

- API 인증 토큰 발급은 **"Basic"** 서비스 상품 이상에서 이용이 가능합니다.
    
- 발급은 이메일([dooray@nhn.com](mailto:dooray@nhn.com))로 문의를 주셔야 하며, 확인후 수동 발급 처리를 도와드리고 있습니다.
    

### API 인증 토큰 사용 방법

- API 호출시 Authorization 헤더와 함께 사용합니다.
    

예)

- 민간 클라우드
    

```
$ curl -H 'Authorization: dooray-api {TOKEN}' https://admin-api.dooray.com/admin/v1/members/{member-id}
```

- 공공 클라우드
    

```
$ curl -H 'Authorization: dooray-api {TOKEN}' https://admin-api.gov-dooray.com/admin/v1/members/{member-id}
```

- 공공 업무망 클라우드
    

```
$ curl -H 'Authorization: dooray-api {TOKEN}' https://admin-api.gov-dooray.co.kr/admin/v1/members/{member-id}
```

- 금융 클라우드
    

```
$ curl -H 'Authorization: dooray-api {TOKEN}' https://admin-api.dooray.co.kr/admin/v1/members/{member-id}
```

- json 포맷을 사용합니다.
    

### 요청 메시지

- 모든 요청에 'Authorization' 헤더를 포함하여 요청합니다.
    
- json body 를 포함하여 보내야 하는 메시지의 경우, `Content-Type` 헤더를 명시하여야 합니다.
    

```
    Content-Type: application/json
```

#### 목록형 응답

- 목록형으로 응답을 제공하는 경우, 페이징을 위해 `page` 와 `size` Parameter 를 받습니다.
    
    - 입력이 없는 경우 기본 값은 각각 0, 20 입니다.
        
    - page 는 0 부터 시작합니다.
        
    - size 최댓값은 200 입니다.
        

### 응답 메시지

- 응답 결과 json 에 스펙에 명시되지 않은 추가 필드가 응답될 수 있습니다.
    
    - 클라이언트에서는 스펙에 명시되지 않은 추가 필드는 무시합니다.
        

#### 응답 결과 해석

- HTTP Status 응답 코드와 Body 내의 `header` 블럭을 사용하여 기본 결과를 표시합니다.
    
- 사용하는 HTTP Status 응답 코드는 다음과 같습니다.
    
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
        
    - 422: 요청 형식이나 내용은 적절하지만, 현재 처리할 수 없는 요청인 경우. (예. quota 를 넘기는 등)
        
    - 429: 너무 많은 요청을 보내는 경우
        
    - 500: 서버에서 작업에 실패한 경우
        
- 그 외 상세한 정보가 필요한 경우 응답 body 내의 `header.resultCode, header.resultMessage` 를 사용합니다.
    
    - `header.resultMessage` 는 사람을 위해 제공되는 필드입니다.
        
    - `header.resultMessage` 는 이해하기 쉬운 형태로 예고 없이 변경될 수 있습니다.
        
    - `header.resultMessage` 는 적절한 응답인지 확인을 위해 프로그램 로직에서 사용하는 것을 지양해야 합니다.
        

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
    

### id 포맷

- `id` 로 표현되는 값은 숫자로 보이더라도, 문자열형으로 다루어야 합니다.
    
    - javascript 표준에서 제대로 다룰 수 없는 크기의 숫자입니다.
        
    - javascript 에서 숫자로 다루는 경우 값이 바뀌는 문제가 있습니다.
        

### 추가 예정 API

- 추가 예정 API 를 선공개 하는 경우가 있습니다.
    
    - 추가 예정 API 는 실제 기능 오픈시에 변경 가능성이 있습니다.
        

# API 스펙

## Email-Addresses

### GET /admin/v1/email-addresses/{email-address}

- **Method**: `GET`
- **Path**: `/admin/v1/email-addresses/{email-address}`
- **설명**: 테넌트 내의 이메일 주소를 확인합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "emailAddress": "{email-address}",        "type": "account",                       /* account, distribution_list, project_email, channel_email, forward_only_member */        "account": {            "organizationMemberId": ""        }    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당하는 이메일 주소 없음
- 500 서버 오류
- 참고
- `type`이 `account` 인 경우에만, detail block 이 포함됩니다.
- 위 응답에서 "account" 블럭
- type 종류
- `account`: 계정 메일 주소
- `distribution_list`: DL(메일 그룹) 메일 주소
- `project_email`: 프로젝트 메일 주소
- `channel_email`: 메신저 대화방 메일 주소
- `forward_only_member`: 포워딩 전용 메일 주소

## MailDomains

### GET /admin/v1/mail-domains

- **Method**: `GET`
- **Path**: `/admin/v1/mail-domains`
- **설명**: 테넌트에 별도로 메일 수신을 위해 등록한 자체 도메인 목록을 응답합니다.

#### Request

- Parameters
    

```
    page={}             /* 기본값 0 */
    size={}             /* 기본값 20 */
```

- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "mailDomain": "user-domain.com"    }],    "totalCount": 1,}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Organizations

### GET /admin/v1/organizations

- **Method**: `GET`
- **Path**: `/admin/v1/organizations`
- **설명**: 테넌트(tenant)의 하위 조직(organization) 목록을 조회합니다. 테넌트는 1개 이상의 organizations 로 이루어져 있습니다. 그룹 회사의 경우, organization 은 그룹을 구성하는 회사 정도로 이해할 수 있습니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "1",        "name": "회사이름",        "code": "{organization-code}",        "description": "organization 설명"    }],    "totalCount": 1,}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Organizations > Domains

### GET /admin/v1/organizations/{organization-id}/domains

- **Method**: `GET`
- **Path**: `/admin/v1/organizations/{organization-id}/domains`
- **설명**: 설명 없음

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "doorayMailDomain",        "domain": null    }, {        "id": "customMailDomain",        "domain": ""    }],    "totalCount": 3}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류
- `doorayMailDomain` 은 dooray 에서 기본으로 제공하는 메일 도메인.
- 예) `(userdomain).dooray.com`
- `customMailDomain` 은 고객이 해당 조직에 수신 설정한 메일 도메인.
- 예) `user-domain.com`
- `GET /admin/v1/mail-domains` 목록에 나오는 것 중 하나를 선택하여 등록할 수 있음.
- 해당 조직의 DL 주소는 `customMailDomain` 을 사용함.

### PUT /admin/v1/organizations/{organization-id}/domains/customMailDomain

- **Method**: `PUT`
- **Path**: `/admin/v1/organizations/{organization-id}/domains/customMailDomain`
- **설명**: 조직(organization)에 메일 도메인을 설정합니다. 테넌트에 등록된 도메인 (`/admin/v1/mail-domains`) 중에 선택 가능합니다. 조직 멤버의 메일을 "자동"으로 생성하는 경우 사용자 메일 주소의 도메인으로 사용합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "domain": "domain.tld"}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 입력 오류 - 설정하려는 도메인이 테넌트에 등록된 도메인이 아님
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Organizations > Departments

### POST /admin/v1/organizations/{organization-id}/departments/organize

- **Method**: `POST`
- **Path**: `/admin/v1/organizations/{organization-id}/departments/organize`
- **설명**: 조직 단위로 전체 조직도를 재정리합니다. 조직 하위의 모든 부서 정보가 입력되어야 합니다.

#### Request

- Body
    

```
{    "departments": [{        "externalKey": "",        "name": "",        "parentDepartmentExternalKey": "",        "displayOrder": "",        "emailLocalPart": ""    }]}
```

|이름|데이터 타입|필수 여부|설명|제한|
|---|---|---|---|---|
|externalKey|string|O|부서를 구분할 때 사용하는 키|- 2자 이상의 영문 소문자, 숫자, 특수 기호(-_.)만 입력 가능합니다.<br>    <br>- 특수 기호는 맨 앞과 뒤, 연속하여 사용할 수 없습니다.<br>    <br>- 글자수 64자 제한|
|name|string|O|부서의 이름|- 글자수 128자 제한|
|parentDepartmentExternalKey|string|O|부서간 상하위 관계를 나타낼때 사용합니다. a1000(externalKey) 부서의 하위부서인 경우 특정 해당 필드에 a1000를 입력합니다.|- 최상위 부서인 경우 입력하지 않아도 됩니다.<br>    <br>- 최상위 부서는 조직마다 하나만 존재할 수 있습니다.|
|displayOrder|string|X|동일 위치의 부서간 순서를 정할 때 사용합니다.|- 오름차순으로 정렬됩니다.<br>    <br>    - 값이 낮을수록 먼저 보입니다.|
|emailLocalPart|string|X|부서 메일을 사용하시려면 메일주소의 local part 부분을 입력해주시면 됩니다.|- example 입력시 [example@domain.com](mailto:example@domain.com)부서메일주소가 생성됩니다.<br>    <br>- 부서메일이 메일 수신시 부서 구성원들에게 메일이 전송됩니다.<br>    <br>- 글자수 64자 제한|

##### Request body example

```
{  "departments": [    {      "externalKey": "a1000",      "name": "최상위 부서"    },    {      "externalKey": "b1000",      "name": "하위 부서",      "parentDepartmentExternalKey": "a1000",      "displayOrder": "0" // 하위부서2 보다 먼저 보임    },    {      "externalKey": "b2000",      "name": "하위 부서2",      "parentDepartmentExternalKey": "a1000",      "displayOrder": "1",      "emailLocalPart": "local_part"    }  ]}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 입력 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Organizations > Services > Member ACL

### POST /admin/v1/organizations/{organization-id}/services/{service-name}/member-acl

- **Method**: `POST`
- **Path**: `/admin/v1/organizations/{organization-id}/services/{service-name}/member-acl`
- **설명**: member-acl 에 규칙을 추가합니다.

#### Request

```
{    "organizationMemberId": "1",    "allow": true                   /* true: 접속을 허용 */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 입력 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### GET /admin/v1/organizations/{organization-id}/services/{service-name}/member-acl

- **Method**: `GET`
- **Path**: `/admin/v1/organizations/{organization-id}/services/{service-name}/member-acl`
- **설명**: member-acl 목록을 확인합니다.

#### Request

- Parameter
    

```
    organizationMemberId={organizationMemberId}    /* 특정 멤버 ID 에 대한 설정을 필터해서 봅니다. */
```

- 요청 예시
    

```
    GET /admin/v1/organizations/{organization-id}/services/mail-web/member-acl?organizationMemberId={organizationMemberId}
    # 특정 사용자에게 설정된 `mail-web` 서비스의 별도 acl 이 있는지 확인합니다.
    # 특정 사용자에게 설정된 별도 member-acl 이 없는 경우에는 빈 배열 `"result": []` 이 응답됩니다.
```

#### Response

```
{    "header": {        "isSuccessful": true,            "resultCode": 0,            "resultMessage": ""    },    "result": [{        "organizationMember": {            "id": "1"        },        "allow": true    }],    "totalCount": 1}
```

#### HTTP Status

- 원문에 별도 명시 없음

### PUT /admin/v1/organizations/{organization-id}/services/{service-name}/member-acl

- **Method**: `PUT`
- **Path**: `/admin/v1/organizations/{organization-id}/services/{service-name}/member-acl`
- **설명**: member-acl 업데이트를 합니다. overwrite 로 동작합니다. **주의** 요청 내용으로 해당 서비스(service-name)의 member-acl 전체를 교체하는 API 입니다.

#### Request

```
[{    "organizationMemberId": "1",    "allow": true}]
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 입력 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/organizations/{organization-id}/services/{service-name}/member-acl/delete

- **Method**: `POST`
- **Path**: `/admin/v1/organizations/{organization-id}/services/{service-name}/member-acl/delete`
- **설명**: member-acl 에서 특정 사용자를 제거합니다.

#### Request

```
{    "organizationMemberIdList": [""]}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 입력 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Organizations > Services > IP ACL

### GET /admin/v1/organizations/{organization-id}/services/{service-name}/ip-acl

- **Method**: `GET`
- **Path**: `/admin/v1/organizations/{organization-id}/services/{service-name}/ip-acl`
- **설명**: {service-name} 에 해당하는 서비스의 등록된 접근 허용, 차단 ip 룰을 확인합니다.

#### Request

- Parameter
    

없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultMessage": "",        "resultCode": 0    },    "result": [        {            "ipCidr": "1.1.1.32/28",            "allow": false,                // true, false            "comment": ""        }    ],    "totalCount": 1}
```

$.result[].ipCidr - ip 혹은 cidr 형식  
$.result[].allow - ipCidr에 해당하는 ip로 접근시 차단, 허용 여부

- true - 허용
    
- false - 차단

#### HTTP Status

- 200 성공
- 401 권한 없음
- 404 서비스 없음
- 500 서버 오류

### PUT /admin/v1/organizations/{organization-id}/services/{service-name}/ip-acl

- **Method**: `PUT`
- **Path**: `/admin/v1/organizations/{organization-id}/services/{service-name}/ip-acl`
- **설명**: {service-name} 에 해당하는 서비스의 접근 허용, 차단 ip 룰을 등록합니다. override 형식으로 동작합니다. (요청시 기존 설정을 지우고 request body 내용으로 업데이트)

#### Request

- Body
    

```
[    {        "ipCidr": "1.1.1.33",        "allow": true,        "comment": ""    },    {        "ipCidr": "1.1.1.32/28",        "allow": false,        "comment": ""    },    {        "ipCidr": "1.1.1.0/24",        "allow": true,        "comment": ""    }]
```

request body 배열의 순서가 중요합니다.  
acl 판단시 배열의 첫번째 원소 부터 순차적으로 ip acl 룰을 적용합니다.

예시)

1. 1.1.1.33 - ip 접속시 true 허용
    
2. 1.1.1.32/28 - 1.1.1.32 ~ 1.1.1.47 ip 접속시 false로 차단
    
3. 1.1.1.0/24 - 1.1.1.0 ~ 1.1.1.255 ip 접속시 true 허용
    

즉, 1.1.1.33 허용✅, 1.1.1.34 차단⛔️, 1.1.1.48 허용✅

##### 잘못 설정된 Request Body

```
[    {        "ipCidr": "1.1.1.33",        "allow": true,        "comment": ""    },    {        "ipCidr": "1.1.1.0/24",        "allow": true,        "comment": ""    },    {        "ipCidr": "1.1.1.32/28",        "allow": false,        "comment": ""    }]
```

두번째 rule에 세번째 rule의 ip range를 범위가 포함하여, 1.168.1.34 ip로 접근시에도 차단되지 않고 허용됩니다.

1. 첫번째 룰(1.1.1.33)에 매칭 되지않아 다음 rule을 확인
    
2. 두번째 룰(1.1.1.0/24)에 1.168.1.34 포함하기 때문에 설정된 allow로 동작

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 입력 오류
- 401 권한 없음
- 404 서비스 없음
- 500 서버 오류

## Members

### POST /admin/v1/members

- **Method**: `POST`
- **Path**: `/admin/v1/members`
- **설명**: 멤버를 생성합니다.

#### Request

- Body
    

```
{    "idProviderType": "",               /* sso, service 둘 중 선택 가능 */    "idProviderUserId": "",             /* SSO 인 경우, SSO 프로그램이 주는 응답과 동일해야 함 */    "name": "",                         /* 사용자 이름 */    "userCode": "",                     /* 사용자 아이디, 설정에 따라 이메일의 local part 가 될 수 있음, 영문소문자, 숫자, '.', '-', '_' 만 가능, 20글자 제한 */    "externalEmailAddress": "",         /* 외부 이메일 주소, Dooray 외부로 연락을 받을 연락처 */    "extensionNumber": "",              /* 내선번호 */    "defaultOrganizationId": "",        /* 테넌트에 org 가 하나면, 자동 지정이 됨 */    "tenantMemberRole": "",             /* member guest 만 지정 가능, admin, owner 등은 불가능 */    "locale": "",                       /* 사용자 언어, ko_KR ja_JP en_US zh_CN */    "timezoneName": "Asia/Seoul",       /* 사용자 타임존 이름 */    "englishName": "",                  /* 사용자의 영어 이름 */    "nativeName": "",                   /* 사용자 모국어로 쓴 사용자 이름, 한국에 근무하는 일본인인 경우 일본어 이름 */    "nickname": "",                     /* 사용자 별명 */    "displayMemberId": "",              /* 해당 테넌트에서 식별하여 표시하는 ID 예). 사번, 학번 등 */    "officeHours": {                    /* 사용자 근무 시간 */        "begin": "09:30",        "end": "18:30"    },    "expirationDate": "",               /* 만료 일자를 지정, 게스트에만 적용됨. ISO8601 형식 - 2018-11-12T14:29:50+09:00   */    "gender": "", // 성별 : male, female    "additional": {                     /* 조직도를 사용하는 경우 추가로 지정할 수 있는 정보 */        "phoneList": [{ "default": true, "number": "" }],   /* 휴대 전화번호 */        "telList":   [{ "default": true, "number": "" }],   /* 전화번호 */        "faxList":   [{ "default": true, "number": "" }],   /* fax */        "jobRankId": "",                 /* 직위 ID */        "jobRankExternalKey": "",        /* 직위 외부 키 */        "departmentPositionList": [{            "departmentId": "", // 부서 ID            "positionId": "", // 직책 ID            "primaryFlag": true, // 대표 부서 여부, 기본 값 : 모든 부서에서 생략 시, 첫 번째 부서가 true, 나머지는 false            "leaderFlag": false // 부서장 여부        }],        "duty": "",                                /* 담당 업무 */        "entryDate": "2023-03-03",                 /* 입사일 */        "birthday": {            "date": "2020-01-20" // 생일        },        "workplace": {          "externalKey": "", // 근무지 코드(externalKey)          "detailAddress": "" // 상세 주소        }    },    "employmentTypeId": "", // 고용형태 ID    "employmentType": "", // 고용형태 이름, 고용형태 ID 없을때에만 동작    "externalKey": "" // 고객사 연동 키. 테넌트 내 유니크 해야함}
```

|이름|데이터 타입|필수 여부|설명|주의사항|
|---|---|---|---|---|
|idProviderType|string|X|멤버의 idp 타입|- 한 테넌트에서 인증 방법을 하나만 사용한다면 `idProviderType` 은 보내지 않으셔도 됩니다.<br>    <br>- 한 테넌트에서 인증 방법을 여러 개 사용하는 경우, idProviderType을 설정해주셔야 합니다.<br>    <br>    - `sso` 인증을 하는 계정의 경우 `sso` 로 지정하여 계정을 생성합니다.<br>        <br>    - Dooray 에서 제공하는 인증을 사용하는 경우 `service`로 지정하여 계정을 생성합니다.|
|idProviderUserId|string|X|sso 프로그램에서 주는 멤버의 id|- idProviderType값이 SSO라면 반드시 입력해주세요.<br>    <br>    - 글자수 255자 제한|
|name|string|O|사용자 이름|- 글자수 60자 제한|
|userCode|string|O|사용자 아이디|- `userCode` 는 다음의 형태로 구성할 수 있습니다.<br>    <br>    - 영문 소문자, 숫자, 특수문자 중 다음을 사용할 수 있습니다. '.', '-', '_'<br>        <br>        - 특수문자는 연속으로 사용할 수 없습니다.<br>            <br>        - 특수문자는 제일 앞과 제일 뒤에 사용할 수 없습니다.<br>            <br>    - 글자수 20자 제한|
|externalEmailAddress|string|X|외부 이메일 주소|- Dooray 외부로 연락을 받을 연락처. 비밀번호 찾기 등의 서비스에 활용되니 입력 권장합니다.<br>    <br>- 글자수 100자 제한|

그 외 필드는 필수 값이 아닙니다.

- 필수 값이 아닌 필드에 값이 없다면, 필드 자체가 없어도 됩니다. 아래 `Request body example` 부분을 참고 해주세요.
    
- `userCode` 는 다음의 형태로 구성할 수 있습니다.
    
    - 영문 소문자, 숫자, 특수문자 중 다음을 사용할 수 있습니다. '.', '-', '_'
        
        - 특수문자는 연속으로 사용할 수 없습니다.
            
        - 특수문자는 제일 앞과 제일 뒤에 사용할 수 없습니다.
            
    - 20 글자 제한
        
- 한 테넌트에서 인증 방법을 하나만 사용한다면 `idProviderType` 은 보내지 않으셔도 됩니다.
    
- 한 테넌트에서 인증 방법을 여러 개 사용하는 경우,
    
    - `sso` 인증을 하는 계정의 경우 `sso` 로 지정하여 계정을 생성합니다.
        
    - Dooray 에서 제공하는 인증을 사용하는 경우 `service`로 지정하여 계정을 생성합니다.
        
- SSO 멤버 생성은 SSO 연동 이후 부터 생성하실 수 있습니다.
    
    - 테넌트에 SSO 연동 전 `idProdivderType : "sso"`으로 멤버 생성 하실 경우 400 에러 응답합니다.
        

타임존 `timezoneName` 목록

```
    America/Fortaleza
    America/Noronha
    Asia/Ashgabat
    Asia/Bangkok
    Asia/Dhaka
    Asia/Kabul
    Asia/Kathmandu
    Asia/Kolkata
    Asia/Muscat
    Asia/Seoul
    Asia/Tehran
    Asia/Tokyo
    Asia/Yangon
    Atlantic/Azores
    Australia/Canberra
    Australia/Darwin
    Australia/Eucla
    Australia/Lord_Howe
    Canada/Atlantic
    Canada/Central
    Canada/Mountain
    Canada/Newfoundland
    Canada/Pacific
    Europe/Amsterdam
    Europe/Athens
    Europe/London
    Europe/Moscow
    Hongkong
    Pacific/Auckland
    Pacific/Marquesas
    Pacific/Noumea
    US/Alaska
    US/Eastern
    US/Hawaii
    US/Samoa
```

idProviderType값이 service인 멤버 비밀번호 설정 방법

- 비밀번호 찾기
    
- POST /admin/v1/members/{member-id}/send-password-setup-mail api를 통해 비밀번호 설정 메일 발송
    
- admin 페이지에서 관리자가 변경
    
- admin 페이지에서 비밀번호 설정 메일 발송
    

#### Request body example

```
{  "idProviderType": "sso",  "idProviderUserId": "",  "name": "홍길동",  "userCode": "hongildong123",  "externalEmailAddress": "hong@gmail.com"}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": 2977438428294281543       /* 숫자형으로 응답 */    }}
```

- 구현 참고 사항
    
    - 응답에 `result.id` 부분이 다른 API 응답과 다르게 숫자형으로 응답됨.
        
    - API 차기 버전에서 문자형으로 수정될 예정.

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 409 생성 실패
- idProviderUserId, userCode 등이 겹치는 사용자가 이미 있음
- 멤버 생성할 때 계약 인원 초과로 실패
- 500 서버 오류

### GET /admin/v1/members

- **Method**: `GET`
- **Path**: `/admin/v1/members`
- **설명**: 멤버 목록을 조회합니다.

#### Request

- Parameters
    

```
    externalEmailAddress={}                 /* 외부 이메일 주소로 필터링 */
    idProviderUserId={}
    idProviderUserIds={idProviderUserId},{idProviderUserId}   /* idProviderUserId 완전 일치, 복수 검색, 최대 100개 허용. */
    userCode={}                             /* userCode 부분 일치 */
    userCodeExact={}                        /* userCode 완전 일치 (deprecated) */
    exactUserCode={}                        /* userCode 완전 일치 */
    exactUserCodes={userCode},{userCode}    /* userCode 완전 일치, 복수 검색, 최대 100개 허용. */
    tenantMemberRole={}                     /* leaver */
    page={}                                 /* 기본값 0 */
    size={}                                 /* 기본값 20 */
```

참고

- 이 API 는 기본적으로 탈퇴자(leaver)는 응답하지 않습니다.
    
- 탈퇴자 정보를 확인하고 싶은 경우는 `tenantMemberRole=leaver` 필터를 사용하여 요청하여야 합니다.
    

```
    # 예 - idProviderUserId 가 629 인 탈퇴자 정보 요청
    GET /admin/v1/members?tenantMemberRole=leaver&idProviderUserId=629
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "",        "idProviderType": "",               /* sso, service */        "idProviderUserId": "",        "name": "",        "userCode": "",        "externalEmailAddress": "",        "extensionNumber": "",        "defaultOrganization": {            "id": ""        },        "tenantMemberRole": "",             /* owner, admin, member, guest, leaver */        "status": "dormant",                /* dormant(일시정지), autoDormant(자동정지) */        "locale": "",        "timezoneName": "",        "englishName": "",        "nativeName": "",        "nickname": "",        "displayMemberId": "",        "officeHours": {            "begin": "09:30",            "end": "18:30"        },        "gender": "", // 성별 : male, female        "additional": {            "phoneList": [{ "default": true, "number": "" }],            "telList":   [{ "default": true, "number": "" }],            "faxList":   [{ "default": true, "number": "" }],   /* fax */            "jobRankId": "",            "duty": "",                      /* 담당 업무 */            "entryDate": "2023-03-03",                 /* 입사일 */            "birthday": {               "date": "2023-03-03" // 생일            },            "workplace": {              "id": "", // 근무지 ID              "externalKey": "", // 근무지 코드(externalKey)              "name": "", // 근무지 이름              "postalCode": "", // 근무지 우편번호              "address": "", // 근무지 주소              "detailAddress": "" // 상세 주소            }        },        "employmentType": { //  고용형태 Id            "id": ""        },        "externalKey": "" // 고객사 연동 키   }],   "totalCount": 1}
```

`status` 응답 필드는 해당 멤버가 dormant(일시정지), autoDormant(자동정지) 일 경우에만 포함하여 응답됩니다.

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### GET /admin/v1/members/{member-id}

- **Method**: `GET`
- **Path**: `/admin/v1/members/{member-id}`
- **설명**: 사용자 한 명의 정보를 확인합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "idProviderType": "",               /* sso, service */        "idProviderUserId": "",        "name": "",        "userCode": "",        "externalEmailAddress": "",        "defaultOrganization": {            "id": ""        },        "tenantMemberRole": "",             /* owner, admin, member, guest, leaver */        "status": "dormant",                /* dormant(일시정지), autoDormant(자동정지) */        "locale": "",        "timezoneName": "",        "englishName": "",        "nativeName": "",        "nickname": "",        "displayMemberId": "",        "officeHours": {            "begin": "09:30",            "end": "18:30"        },        "gender": "", // 성별 : male, female        "additional": {            "phoneList": [{ "default": true, "number": "" }],            "telList":   [{ "default": true, "number": "" }],            "faxList":   [{ "default": true, "number": "" }],   /* fax */            "jobRankId": "",            "duty": "",                      /* 담당 업무 */            "entryDate": "2023-03-03",                 /* 입사일 */            "birthday": {               "date": "2023-03-03" // 생일            },            "workplace": {              "id": "", // 근무지 ID              "externalKey": "", // 근무지 externalKey              "name": "", // 근무지 이름              "postalCode": "", // 근무지 우편번호              "address": "", // 근무지 주소              "detailAddress": "" // 상세 주소            }        },        "employmentType": { //  고용형태 Id            "id": ""        },        "externalKey": "" // 고객사 연동 키   },   "totalCount": 1}
```

`status` 응답 필드는 해당 멤버가 dormant(일시정지), autoDormant(자동정지) 일 경우에만 포함하여 응답됩니다.

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### PUT /admin/v1/members/{member-id}

- **Method**: `PUT`
- **Path**: `/admin/v1/members/{member-id}`
- **설명**: 사용자의 정보를 수정합니다. idProviderType 을 sso -> service 타입으로 변경 하신 경우 패스워드 설정해주셔야 정상 이용할 수 있습니다. 비밀번호 변경 방법

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "idProviderType": "",    "idProviderUserId": "",    "name": "",    "externalEmailAddress": "",    "extensionNumber": "",    "defaultOrganizationId": "",    "locale": "",    "timezoneName": "",    "englishName": "",    "nativeName": "",    "nickname": "",    "displayMemberId": "",    "officeHours": {        "begin": "09:30",        "end": "18:30"    },    "gender": "", // 성별 : male, female    "additional": {        "phoneList": [{ "default": true, "number": "" }],        "telList":   [{ "default": true, "number": "" }],        "faxList":   [{ "default": true, "number": "" }],   /* fax */        "jobRankId": "", // 직위 ID        "jobRankExternalKey": "", // 직위 외부 키        "departmentPositionList": [{            "departmentId": "", // 부서 ID            "positionId": "", // 직책 ID            "primaryFlag": true, // 대표 부서 여부, 기본 값 : 모든 부서에서 생략 시, 첫 번째 부서가 true, 나머지는 false            "leaderFlag": false // 부서장 여부        }],        "duty": "",        "entryDate": "2023-03-03", // 입사일        "birthday": {            "date": "2023-03-03" // 생일        },        "workplace": {          "id": "", // 근무지 ID          "detailAddress": "" // 상세 주소        }    },    "employmentTypeId": "", // 고용형태 ID    "employmentType": "", // 고용형태 이름, 고용형태 ID 없을때에만 동작    "externalKey": "" // 고객사 연동 키. 테넌트 내 유니크 해야함}
```

##### Request body example

`nickname`만 변경시 아래와 같은 request body로 요청주시면 됩니다.

```
{  "nickname": "변경할 닉네임"}
```

idProviderUserId의 경우, 이미 등록된 idProviderUserId를 입력시 409 에러응답을 받습니다.

- 해당 멤버에게 설정된 값 포함입니다.
    
    - e.g. `idProviderUserId` 값이 123 으로 설정된 멤버에게 다시 123으로 업데이트하는 경우에도 409 에러 응답합니다.
        

```
{  "idProviderUserId": "{변경 값}"}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 사용자 없음
- 409 충돌
- idProviderUserId, userCode 등이 겹치는 사용자가 이미 있음
- 500 서버 오류

### POST /admin/v1/members/{member-id}/change-user-code

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/change-user-code`
- **설명**: 사용자의 `userCode`를 변경합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "userCode": ""}
```

|이름|데이터 타입|필수 여부|설명|주의사항|
|---|---|---|---|---|
|userCode|string|O|사용자의 userCode(아이디)를 변경합니다.|- `userCode` 는 다음의 형태로 구성할 수 있습니다.<br>    <br>    - 영문 소문자, 숫자, 특수문자 중 다음을 사용할 수 있습니다. '.', '-', '_'<br>        <br>        - 특수문자는 연속으로 사용할 수 없습니다.<br>            <br>        - 특수문자는 제일 앞과 제일 뒤에 사용할 수 없습니다.<br>            <br>    - 글자수 20자 제한|

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 사용자 없음
- 409 값이 중복 되는 사용자가 이미 있음
- 500 서버 오류

### POST /admin/v1/members/{member-id}/leave

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/leave`
- **설명**: 사용자를 탈퇴처리합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/members/{member-id}/set-dormant

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/set-dormant`
- **설명**: 사용자를 일시정지 상태로 변경합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/members/{member-id}/set-active

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/set-active`
- **설명**: 일시정지 사용자를 활성화 합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/members/{member-id}/set-tenant-member-role

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/set-tenant-member-role`
- **설명**: 사용자의 role 을 변경합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "tenantMemberRole": "member"            /* admin member guest dummy 가능 */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 사용자 입력 오류
- 존재하지 않거나 허용하지 않는 role 명 입력 등
- 401 권한 없음
- 403 권한 없음
- 409 충돌
- 멤버 role 변경할 때 계약 인원 초과로 실패
- 500 서버 오류

### POST /admin/v1/members/{member-id}/set-expiration-date

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/set-expiration-date`
- **설명**: guest 사용자의 만료일을 정합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "expirationDate": "2018-11-12T14:29:50+09:00"           /* ISO8601 형식 */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 사용자 입력 오류 - 날짜 포맷팅 오류, 사용자가 guest role 이 아닌 경우
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/members/{member-id}/managers/organize

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/managers/organize`
- **설명**: 해당 멤버(member-id)의 매니저(관리자) 목록을 설정합니다. 대상 멤버는 손님(`guest`) 또는 업무계정(`sub_member`) role 이어야 합니다. 요청 바디로 전달된 멤버 ID 목록으로 기존 매니저 목록이 교체됩니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
[    "3204376758577883136",   /* 매니저로 지정할 멤버의 organizationMemberId */    "3204376758577883137"]
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 사용자 입력 오류
- 요청 바디 누락
- 대상 멤버가 손님(`guest`)/업무계정(`sub_member`) role 이 아닌 경우
- 401 권한 없음
- 404 존재하지 않는 member-id 인 경우
- 500 서버 오류

### POST /admin/v1/members/{member-id}/profile-image

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/profile-image`
- **설명**: 사용자의 프로필 이미지를 업로드 합니다.

#### Request

```
ContentType: multipart/form-data
- type=file, name=file 인 파라미터로 이미지를 업로드 해야합니다.
```

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 사용자 입력 오류 - 이미지 포맷이 다르거나 입력 포맷이 맞지 않는 경우
- 401 권한 없음
- 404 존재하지 않는 member-id 인 경우
- 500

### POST /admin/v1/members/{member-id}/send-password-setup-mail

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/send-password-setup-mail`
- **설명**: 해당하는 멤버에게 비밀번호 초기화 메일 전송합니다. idProviderType이 sso인 멤버는 에러가 발생합니다.

#### Request

```
{  "locale": "ko_KR"}
```

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 idProviderType이 sso인 멤버인 경우
- 401 권한 없음
- 404 존재하지 않는 member-id 인 경우
- 500

### POST /admin/v1/members/{member-id}/send-welcome-mail

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/send-welcome-mail`
- **설명**: member-id 해당하는 멤버에게 가입 환영 안내 메일을 전송합니다.

#### Request

- 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultMessage": "",        "resultCode": 0    },    "result": {        "emailAddress": "example@dooray.com"     }}
```

- emailAddress - 가입 환영 안내 메일을 전송한 이메일 주소

#### HTTP Status

- 원문에 별도 명시 없음

### POST /admin/v1/members/is-creatable

- **Method**: `POST`
- **Path**: `/admin/v1/members/is-creatable`
- **설명**: 멤버를 생성할 수 있는 조건을 확인합니다.

#### Request

```
{    "userCode": ""}
```

- 주어지는 `userCode`로 생성할 수 있는지 확인합니다.
    
    - 이미 있는 `userCode` 인 경우 실패 응답 합니다.
        
    - 조건에 맞지 않는 `userCode` 이면 실패 응답 합니다.

#### Response

- 성공
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 - 성공
- 400 - 기타 이유로 실패
- 409 - userCode 가 겹치는 경우

### POST /admin/v1/members/{member-id}/logout

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/logout`
- **설명**: 사용자의 agentType별 세션을 모두 로그아웃 처리합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "agentType": "browser",     /* 필수: browser, mobile_app, desktop_messenger, desktop_drive */    "reason": ""                /* 필수: 로그아웃 사유 */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [        {            "deviceType": "",   /* 디바이스 타입 */            "osName": "",       /* OS 이름 */            "clientName": ""    /* 클라이언트 이름 */        }    ],    "totalCount": 1}
```

#### HTTP Status

- 200 성공
- 400 잘못된 agentType
- 401 권한 없음
- 403 권한 없음
- 404 해당하는 멤버 없음
- 500 서버 오류

### POST /admin/v1/members/{member-id}/change-password

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/change-password`
- **설명**: 사용자의 비밀번호를 변경합니다. dooray-idp 테넌트인 경우에만 사용 가능합니다. idProviderType이 `service`인 멤버만 비밀번호 변경이 가능합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "password": ""       /* 변경할 비밀번호 */}
```

|이름|데이터 타입|필수 여부|설명|
|---|---|---|---|
|password|string|O|변경할 비밀번호|

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 비밀번호 제약 조건 위반
- 401 권한 없음
- 403 권한 없음
- 404 해당하는 멤버 없음
- 409 dooray-idp 테넌트가 아닌 경우 / idProviderType이 `sso`인 멤버인 경우
- 500 서버 오류

## Members > MailDrafts

### POST /admin/v1/members/{member-id}/mail-drafts

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/mail-drafts`
- **설명**: 개별 사용자 메일 임시보관함에 메일을 생성합니다. 생성된 메일의 ID 와 URL 을 응답합니다. 사용자 브라우저에서 메일을 이어서 쓸 수 있는 쓰기창 URL 이 제공됩니다.

#### Request

- Body
    

```
{    "users": {        "to": [{            "name": "수신인 이름",            "emailAddress": "localpart1@domainpart"        }],        "cc": [{            "name": "참조인 이름",            "emailAddress": "localpart2@domainpart"        }],        "bcc": [{            "name": "숨은 참조인 이름",            "emailAddress": "localpart3@domainpart"        }]    },    "subject": "제목",    "body": {        "mimeType": "text/html",                /* "text/html" */        "content": "내용"    },    "appendDefaultSignature": false             /* true/false 메일 서명 추가 여부. default: false */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultMessage": "",        "resultCode": 0    },    "result": {        "id": "1",                               /* draft-id */        "url": "/mail/write/draft/1"    }}
```

#### HTTP Status

- 200 - 성공
- 400

### POST /admin/v1/members/{member-id}/mail-drafts/{draft-id}/files

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/mail-drafts/{draft-id}/files`
- **설명**: 기존에 생성되어 있는 mail-draft 에 파일을 첨부합니다.

#### Request

- multipart/form-data

#### Response

```
{    "header": {        "isSuccessful": true,        "resultMessage": "",        "resultCode": 0    },    "result": null}
```

#### HTTP Status

- 200 - 성공
- 400

## Members > Settings

### GET /admin/v1/members/{member-id}/settings/common.vacation

- **Method**: `GET`
- **Path**: `/admin/v1/members/{member-id}/settings/common.vacation`
- **설명**: 사용자의 부재 설정을 조회합니다.

#### Request

- 없음

#### Response

```
{  "header": {    "isSuccessful": true,    "resultCode": 0,    "resultMessage": ""  },  "result": {    "displayProfileFlag": true,    "autoReplyMailFlag": true,    "type": "", // business_trip, education, sick_leave, vacation, temporary_rest, etc, hidden    "startedAt": "",    "endedAt": "",    "message": "",    "comment": "", // type:etc 에 comment 를 입력시 프로필 부재 영역에 기타가 아닌 comment에 설정한 값이 노출됨.    "workflowApprovalType": "hold", // hold(결재 대기), delegation(위임), skip(결재 안함)    "delegatedMemberId": "", // 결재 위임자 memberId, workflowApprovalType 이 delegation 인 경우엔 필수, 그 외엔 무시    "delegatedDepartmentId": "", // 결재를 위임받을 멤버의 부서 id    "mailApproval": {      "delegated": true,    // false (메일 승인 사용 안 함), true (메일 승인 사용 함)      "message": "",      "delegateeIds": [        "",    /* 메일 승인을 위임 받을 organizationMemberId */        "",      ]    },    "workflowDelegations": [      {        "type": "delegation", // hold(결재 대기), delegation(위임), skip(결재 안함)        "departmentId": "",        "delegatee": {          "organizationMemberId": "", // 결제 승인을 위임받을 멤버의 organizationMemberId          "departmentId": ""   // 결제 승인을 위임받을 멤버의 부서 id        }        },      {        "type": "skip",        "departmentId": "",        "delegatee": null      },      {        "type": "hold",        "departmentId": "",        "delegatee": null      }    ],  }}
```

#### HTTP Status

- 원문에 별도 명시 없음

### PUT /admin/v1/members/{member-id}/settings/common.vacation

- **Method**: `PUT`
- **Path**: `/admin/v1/members/{member-id}/settings/common.vacation`
- **설명**: 부재 중 안내 메시지를 설정합니다.

#### Request

```
{  "displayProfileFlag": true, /* Dooray 프로필에 부재중 노출 여부 */  "autoReplyMailFlag": true,  /* 메일 부재중 자동 응답 여부 */  "type": "",  /* business_trip, education, sick_leave, vacation, temporary_rest, etc, hidden 중 선택 */  "startedAt": "2019-12-25T00:00:00+09:00",  /* ISO8601 */  "endedAt": "2019-12-26T00:00:00+09:00",  /* ISO8601 */  "message": "부재중 안내 메시지",   "comment": "", // type:etc 에 comment 를 입력시 프로필 부재 영역에 기타가 아닌 comment에 설정한 값이 노출됨.   "workflowApprovalType": "hold", // hold(결재 대기), delegation(위임), skip(결재 안함)  "delegatedMemberId": "", // 결재 위임자 memberId, workflowApprovalType 이 delegation 인 경우엔 필수, 그 외엔 무시  "delegatedDepartmentId": "", // 결재를 위임받을 멤버의 부서 id  "mailApproval": {    "delegated": true,    "message": "",    "delegateeIds": [      "",      "",    ]  },  "workflowDelegations": [    {      "type": "delegation", // hold(결재 대기), delegation(위임), skip(결재 안함)      "departmentId": "",      "delegatee": {        "organizationMemberId": "",        "departmentId": ""      }    },    {      "type": "skip",      "departmentId": "",      "delegatee": null    },    {      "type": "hold",      "departmentId": "",      "delegatee": null    }  ],}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 사용자 입력 오류 - 날짜 포맷팅 오류 등
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/members/{member-id}/settings/initialize-mail-signature

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/settings/initialize-mail-signature`
- **설명**: 사용자의 메일 기본 서명을 초기화 합니다. 사용자가 이미 생성한 서명이 모두 지워지고 초기 서명으로 덮어써집니다. 생성되는 서명은 다음 특징이 있습니다.

#### Request

- Body
    

```
{    "options": {        "new": true,        "reply": true,        "forward": true    }}
```

- options 가 없는 경우, 모두 true 로 동작합니다.
    
- options 가 있는 경우, options 를 사용합니다.

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 사용자 입력 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Members > MessengerSettings

### GET /admin/v1/members/{member-id}/messenger-settings/notification

- **Method**: `GET`
- **Path**: `/admin/v1/members/{member-id}/messenger-settings/notification`
- **설명**: 메신저 알람 관련 설정 확인

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {      "newMsgSound": "",      "push": "loud",      "notification": "loud"    }}
```

#### HTTP Status

- 200 성공
- 400 사용자 입력 오류 - 날짜 포맷팅 오류, 사용자가 guest role 이 아닌 경우
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### PUT /admin/v1/members/{member-id}/messenger-settings/notification

- **Method**: `PUT`
- **Path**: `/admin/v1/members/{member-id}/messenger-settings/notification`
- **설명**: 메신저 알람 관련 설정 업데이트

#### Request

- Body
    

```
{    "newMsgSound": "",    "push": "loud",                       /* for mobile */    "notification": "loud"                /* for pc */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 사용자 입력 오류 - 날짜 포맷팅 오류, 사용자가 guest role 이 아닌 경우
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Members > Departments

### PUT /admin/v1/members/{member-id}/departments

- **Method**: `PUT`
- **Path**: `/admin/v1/members/{member-id}/departments`
- **설명**: 한 사용자의 부서를 업데이트 합니다. 입력 받은 부서로 전체 덮어 쓰기 합니다.

#### Request

```
[{    "departmentId": "",    "departmentExternalKey": "",    "jobPositionId": "",    "jobPositionExternalKey": "",    "primaryFlag": true,    "leaderFlag": false}]
```

|이름|데이터 타입|필수 여부|설명|주의사항|
|---|---|---|---|---|
|departmentId|string|O|멤버가 속할 부서의 id|- `departmentId`와 `departmentExternalKey` 는 둘 중 하나만 있으면 동작합니다.<br>    <br>    - 둘 다 존재하는 경우 `departmentId` 를 기준으로 동작합니다.<br>        <br>- `departmentId`는 GET /admin/v1/departments 조회 api로 얻을 수 있습니다.|
|departmentExternalKey|string|O|멤버가 속할 부서의 externalKey|- `departmentId`와 `departmentExternalKey` 는 둘 중 하나만 있으면 동작합니다.<br>    <br>    - 둘 다 존재하는 경우 `departmentId` 를 기준으로 동작합니다.<br>        <br>- 글자수 64자 제한|
|jobPositionId|string|X|해당 부서에서의 직책 id|- `jobPositionId`와 `jobPositionExternalKey` 는 둘 중 하나만 있으면 동작합니다.<br>    <br>    - 둘 다 존재하는 경우 `jobPositionId` 를 기준으로 동작합니다.<br>        <br>- `jobPositionId`는 GET /admin/v1/job-positions 조회 api로 얻을 수 있습니다.|
|jobPositionExternalKey|string|X|해당 부서에서의 직책 externalKey|- `jobPositionId`와 `jobPositionExternalKey` 는 둘 중 하나만 있으면 동작합니다.<br>    <br>    - 둘 다 존재하는 경우 `jobPositionId` 를 기준으로 동작합니다.<br>        <br>- 글자수 64자 제한|
|primaryFlag|boolean|O|대표부서 설정 flag|- 대표부서는 반드시 하나만 설정되어야 합니다.|
|leaderFlag|boolean|X|부서장 설정 flag|-|

##### Request body example

```
[  {    "departmentExternalKey": "b2000",    "jobPositionExternalKey": "job1",    "primaryFlag": true,    "leaderFlag": false  }]
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 사용자 입력 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/members/{member-id}/set-primary-department

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/set-primary-department`
- **설명**: 해당 멤버(member-id)의 주 부서를 변경합니다.

#### Request

```
{  "departmentId": "",                    /* 두레이 에서 관리하는 부서 Id */  "departmentExternalKey": "dp22222",    /* 부서 생성시 설정한 externalKey */  "jobPositionId": "",                   /* 두레이 에서 관리하는 직책 Id */  "jobPositionExternalKey": "a1000",     /* 직책 생성시 설정한 externalKey */  "leaderFlag": false                    /* 조직장 여부 */}
```

- departmentId와 departmentExternalKey는 특정 부서의 고유 값입니다.
    
    - 두 값이 모두 있는 경우에는 departmentId를 기준으로 동작합니다.
        
- jobPositionId와 jobPositionExternalKey는 직책의 고유 값입니다.
    
    - 두 값이 모두 있는 경우에는 jobPositionId를 기준으로 동작합니다.
        
- leaderFlag = 이 멤버가 이 부서에서 부서장인지의 여부

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 사용자 입력 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Members > Counts

### GET /admin/v1/members/{member-id}/counts/mail

- **Method**: `GET`
- **Path**: `/admin/v1/members/{member-id}/counts/mail`
- **설명**: 특정 사용자의 안 읽은 메일 수를 응답합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "unread": 0,    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 사용자 없음
- 500 서버 오류

### GET /admin/v1/members/{member-id}/counts/project

- **Method**: `GET`
- **Path**: `/admin/v1/members/{member-id}/counts/project`
- **설명**: 특정 사용자의 프로젝트 업무 현황을 응답합니다.

#### Request

- Parameters
    

```
    fields={}             /* workflow, dueDate, post */
```

- fields 파라미터 없이 요청시 `fields=workflow,dueDate` 와 동일한 응답을 합니다.
    
- fields 명시한 데이터만 조회됩니다.
    
    - fields=post 로 요청시 응답에는 post에 해당하는 응답만 나갑니다.
        
- example) `/admin/v1/members/{member-id}/counts/project?fields=workflow,dueDate`
    
- Body
    
    - 없음

#### Response

- Body
    

```
{  "header": {    "resultCode": 0,    "resultMessage": "",    "isSuccessful": true  },  "result": {    "workflow": {      "backlog": 6,     // 대기      "registered": 65, // 할 일      "working": 27,    // 진행 중      "completed": 0,   // 사용 X      "closed": 1225    // 완료    },    "dueDate": {      "overdue": 9,     // 만기일 지연      "unplanned": 80   // 만기일 미정    },    "post": {      "to": {        "unread": 5     // 미확인 담당업무      },      "cc": {        "unread": 10    // 미확인 참조업무      },      "draft": {        "total": 0      // 임시 작성된 업무      }    }  }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 사용자 없음
- 500 서버 오류

## Members > EmailAddresses

### POST /admin/v1/members/{member-id}/email-addresses

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/email-addresses`
- **설명**: 이메일 주소를 생성합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "emailAddress": "",    "type": "general"                   /* general alias */}
```

- 이메일 주소는, 이미 등록된 도메인에 대한 이메일 주소만 생성 가능합니다.
    
- 이메일 주소에는 두가지 타입이 존재합니다.
    
    - general: 일반 이메일, 한 계정에 한 개만 존재하는 것이 원칙입니다. 프로필, 자동완성 등에 사용되는 수신 이메일 기본 수신이메일 주소 입니다.
        
    - alias: 별칭 이메일, 별도의 수신 이메일 주소를 지정할 수 있습니다. 프로필, 자동완성 등에 사용되지 않습니다.

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 200 성공
- 400 사용자 입력 오류 - 이메일 주소 포맷 오류, 존재하지 않는 이메일 주소 타입 등
- 401 권한 없음
- 403 권한 없음
- 404 해당 사용자 없음
- 409 이미 사용 중인 이메일 주소
- 500 서버 오류

### GET /admin/v1/members/{member-id}/email-addresses

- **Method**: `GET`
- **Path**: `/admin/v1/members/{member-id}/email-addresses`
- **설명**: 한 사용자가 가진 메일 주소 목록을 응답합니다.

#### Request

- Parameters
    

```
    page={}             /* 기본값 0 */
    size={}             /* 기본값 20 */
```

- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "",        "emailAddress": "",        "default": true,                /* 기본 이메일 주소 true false */        "type": "general",              /* 이메일 주소 타입 general alias */    }],    "totalCount": 1,}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 사용자 없음
- 500 서버 오류

### GET /admin/v1/members/{member-id}/email-addresses/{email-address}

- **Method**: `GET`
- **Path**: `/admin/v1/members/{member-id}/email-addresses/{email-address}`
- **설명**: 사용자의 메일 정보를 확인합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "emailAddress": "",        "default": true,                /* 기본 이메일 주소 true false */        "type": "general",              /* 이메일 주소 타입 general alias */    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 사용자 또는 해당 이메일 없음
- 500 서버 오류

### DELETE /admin/v1/members/{member-id}/email-addresses/{email-address}

- **Method**: `DELETE`
- **Path**: `/admin/v1/members/{member-id}/email-addresses/{email-address}`
- **설명**: 사용자의 메일 주소를 삭제합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 사용자 없음
- 500 서버 오류

## Members > EmailForwards

### GET /admin/v1/members/{member-id}/email-forwards

- **Method**: `GET`
- **Path**: `/admin/v1/members/{member-id}/email-forwards`
- **설명**: 특정 사용자가 생성한 개인 포워드 설정 목록을 확인합니다.

#### Request

- Parameters
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "",                     /* email-forward-id */        "organizationMemberId": "",        "emailAddress": "",        "createdAt": "",        "updatedAt": "",        "localSaveFlag": false,        "inTenantEmailAddress": false    }],    "totalCount": 1}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Members > ApiKeys

### POST /admin/v1/members/{member-id}/api-keys/generate

- **Method**: `POST`
- **Path**: `/admin/v1/members/{member-id}/api-keys/generate`
- **설명**: 사용자 개인의 open-api-key 를 생성하는 api 입니다. 생성된 api-key 는 시스템 연동시, 사용자 개인의 권한으로 접근 가능한 정보를 필요로 할 때에 제한적으로 사용하길 권합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "description": ""           /* 생성하는 키의 용도 등 설명 */}
```

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "apiKey": ""            /* 생성 시에 단 한 번 노출 됩니다. */    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 사용자 없음
- 500 서버 오류

### GET /admin/v1/members/{member-id}/api-keys

- **Method**: `GET`
- **Path**: `/admin/v1/members/{member-id}/api-keys`
- **설명**: 사용자에게 발급된 api-key 목록을 확인합니다. apiKey 값 자체를 확인할 수는 없습니다. id 와 description, 생성일만 확인가능합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "",        "description": "",        "createdAt": ""    }],    "totalCount": 1}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 사용자 없음
- 500 서버 오류

## EmailForwards

### POST /admin/v1/email-forwards

- **Method**: `POST`
- **Path**: `/admin/v1/email-forwards`
- **설명**: 특정 사용자의 이메일 포워딩 정보를 등록합니다. 특정 사용자에게 도착하는 메일 전체를 다른 곳으로 포워딩합니다. 관리자가 임의로 등록하는 정보라, 사용자는 포워딩 정보가 등록되었는지 알 수 없습니다.

#### Request

- Body
    

```
{    "organizationMemberId": "",                     /* 메일 수신자 organization-member-id */    "emailAddress": "{local-part}@{domain-part}",   /* 메일을 전달할 곳 이메일 주소 */    "localSaveFlag": true,                          /* 메일을 저장하고 포워딩할 지 여부 */    "applyMailRelayRuleId": "1"                     /* 전달에 적용할 규칙 번호를 지정. */}
```

- `applyMailRelayRuleId` 는 `mail-relay-rules` 등록 결과 나오는 id.

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""                    /* email-forward-id */    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 사용자 없음
- 500 서버 오류

### GET /admin/v1/email-forwards

- **Method**: `GET`
- **Path**: `/admin/v1/email-forwards`
- **설명**: 포워드 설정 목록을 확인합니다.

#### Request

- Parameters
    

```
    organizationMemberIds={},{}     /* 여러 organizationMemberId 를 넣을 수 있습니다. */
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "",                     /* email-forward-id */        "organizationMemberId": "",        "emailAddress": "",        "createdAt": "",        "updatedAt": "",        "localSaveFlag": false,        "applyMailRelayRuleId": "1"   /* 전달에 적용할 규칙 번호를 지정. */    }],    "totalCount": 1}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### PUT /admin/v1/email-forwards/{email-forward-id}

- **Method**: `PUT`
- **Path**: `/admin/v1/email-forwards/{email-forward-id}`
- **설명**: 포워딩 정보를 수정합니다.

#### Request

- Body
    

```
{    "emailAddress": "{local-part}@{domain-part}",   /* 포워딩 목적지 */    "localSaveFlag": false,                         /* 저장 여부 */    "applyMailRelayRuleId": "1"                     /* 전달에 적용할 규칙 번호를 지정. */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 email-forward-id 없음
- 500 서버 오류

### DELETE /admin/v1/email-forwards/{email-forward-id}

- **Method**: `DELETE`
- **Path**: `/admin/v1/email-forwards/{email-forward-id}`
- **설명**: 포워딩 정보를 삭제합니다.

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## ForwardOnlyMembers

### POST /admin/v1/forward-only-members

- **Method**: `POST`
- **Path**: `/admin/v1/forward-only-members`
- **설명**: 포워딩만 제공하는 메일 주소를 등록합니다.

#### Request

```
{    "emailAddress": "",                             /* 수신 메일 주소 */    "forwardEmailAddress": "",                      /* 포워딩할 메일 주소 */    "applyMailRelayRuleId": "{mail-relay-rule-id}"  /* 전달에 적용할 규칙 번호를 지정. */}
```

- `applyMailRelayRuleId` 는 일반적인 경우, null 로 요청하면 됩니다.
    
    - null 인 경우, 목적지 주소 (forwardEmailAddress) 도메인의 mx 를 확인하여 전송합니다.
        
    - 별도 룰이 지정된 경우, mx 확인 없이 룰에 지정된 relay 서버로 전달합니다.

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 200 성공
- 400 입력 오류
- 401 권한 없음
- 403 권한 없음
- 409 생성 실패 emailAddress 가 이미 등록되어 있음
- 500 서버 오류

### GET /admin/v1/forward-only-members

- **Method**: `GET`
- **Path**: `/admin/v1/forward-only-members`
- **설명**: 포워딩만 제공하는 메일 주소를 확인합니다.

#### Request

- Parameters
    

```
    page={}             /* 기본값 0 */
    size={}             /* 기본값 20 */
    emailAddress={}     /* email-address 로 필터, exact matching 으로 동작 합니다. */
```

- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "",        "forwardEmailAddress": "",                      /* 전달할 메일 주소 */        "createdAt": "",        "applyMailRelayRuleId": "{mail-relay-rule-id}"  /* 전달에 적용할 규칙 번호를 지정. */    }],    "totalCount": 1}
```

#### HTTP Status

- 200 성공
- 400 입력 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### GET /admin/v1/forward-only-members/{forward-only-member-id}

- **Method**: `GET`
- **Path**: `/admin/v1/forward-only-members/{forward-only-member-id}`
- **설명**: 포워딩만 제공하는 메일 주소를 확인합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "",        "forwardEmailAddress": "",                      /* 전달할 메일 주소 */        "createdAt": "",        "applyMailRelayRuleId": "{mail-relay-rule-id}"  /* 전달에 적용할 규칙 번호를 지정. */    }}
```

#### HTTP Status

- 200 성공
- 400 입력 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### PUT /admin/v1/forward-only-members/{forward-only-member-id}

- **Method**: `PUT`
- **Path**: `/admin/v1/forward-only-members/{forward-only-member-id}`
- **설명**: 포워딩만 제공하는 메일 주소를 수정합니다.

#### Request

- Body
    

```
{    "forwardEmailAddress": "",                      /* 포워딩할 메일 주소 */    "applyMailRelayRuleId": "{mail-relay-rule-id}"  /* 전달에 적용할 규칙 번호를 지정. */}
```

- `applyMailRelayRuleId` 를 `""`(empty-string) 으로 보내는 경우 `applyMailRelayRuleId` 를 비우게 됩니다.

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 입력 오류
- 401 권한 없음
- 403 권한 없음
- 404 해당 정보 존재하지 않음
- 500 서버 오류

### DELETE /admin/v1/forward-only-members/{forward-only-member-id}

- **Method**: `DELETE`
- **Path**: `/admin/v1/forward-only-members/{forward-only-member-id}`
- **설명**: 포워드 메일 주소를 삭제 합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 입력 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## DepartmentMembers

### GET /admin/v1/department-members

- **Method**: `GET`
- **Path**: `/admin/v1/department-members`
- **설명**: 설명 없음

#### Request

- Parameters
    

```
    page={}             /* 기본값 0 */
    size={}             /* 기본값 20 */
    organizationMemberId={} /* 멤버 ID 로 필터링, 필수 X */
```

- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,            "resultCode": 0,            "resultMessage": ""    },    "result": [{        "organizationMember": {            "id": ""        },        "department": {            "id": ""        },        "jobPosition": {            "id": ""        },        "primaryFlag": true,        "leaderFlag": true    }],    "totalCount": 1}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 404 해당 사용자 없음
- 500 서버 오류

## DistributionList

### POST /admin/v1/distribution-lists

- **Method**: `POST`
- **Path**: `/admin/v1/distribution-lists`
- **설명**: DL 생성합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "name": "메일링그룹이름",                       /* DL 이름 */    "emailAddress": "dl_email@domain.com",          /* DL 주소 - 모두 소문자여야 합니다. */    "description": "메일그룹 설명",                 /* DL 설명 문구 */    "startedAt": "2021-09-10T00:00:00+09:00",       /* DL 유효기간 시작 ISO8601 */    "endedAt": "2051-09-10T00:00:00+09:00",         /* DL 유효기간 만료 ISO8601 */    "allowReceiveExternalMailFlag": true,           /* 테넌트 외부에서 해당 dl 에 메일을 보낼 수 있는지 여부 */    "externalKey": "",                              /* 외부에서 지정하는 키 */    "organizationId": "",                           /* DL 소속 조직 */    "distributionItemList": [{                      /* DL 에 포함되는 메일 주소 */        "type": "distributionMember",        "distributionMember": {            "emailAddress": "mail@domain.com",        }    },{        "type": "distributionList",                 /* DL 에 다시 DL이 포함되는 경우, 다른 DL의 ID */        "distributionList": {            "id": "1"        }    }],    "displayOrder": 1}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 409 생성 실패 emailAddress, externalKey 등이 겹치는 DL 이 이미 존재함
- 500 서버 오류

### GET /admin/v1/distribution-lists

- **Method**: `GET`
- **Path**: `/admin/v1/distribution-lists`
- **설명**: DL 목록을 응답합니다.

#### Request

- Parameters
    

```
    externalKeys={},{}              /* externalKey 를 기준으로 필터링 */
    emailAddresses={},{}
    page={}                         /* 기본값 0 */
    size={}                         /* 기본값 20 */
```

- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "totalCount": 1,    "result": [{        "id": "121324234234",        "emailAddress": "dl_email@domain.com",        "name": "메일링그룹",        "description": "메일그룹 설명",        "startedAt": "2021-09-10T00:00:00+09:00",       /* DL 유효기간 시작 ISO8601 */        "endedAt": "2051-09-10T00:00:00+09:00",         /* DL 유효기간 만료 ISO8601 */        "allowReceiveExternalMailFlag": true,        "externalKey": "",        "organization": {            "id": ""        }    }]}
```

- `displayOrder` 순서로 응답

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### GET /admin/v1/distribution-lists/{distribution-list-id}

- **Method**: `GET`
- **Path**: `/admin/v1/distribution-lists/{distribution-list-id}`
- **설명**: DL 하나의 정보를 응답합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "121324234234",        "emailAddress": "dl_email@domain.com",        "name": "메일링그룹2",        "description": "메일그룹 설명",        "startedAt": "2021-09-10T00:00:00+09:00",        "endedAt": "2051-09-10T00:00:00+09:00",        "allowReceiveExternalMailFlag": true,        "externalKey": "",        "organization": {            "id": "",        },        "distributionItemList": [{            "type": "distributionMember",            "distributionMember": {                "emailAddress": "mail@domain.com",            }        }, {            "type": "distributionList",            "distributionList": {                "id": "1",                "emailAddress": "dl_other@domain.com",                "name": "메일링그룹1"            }        }]    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 존재하지 않는 DL
- 500 서버 오류

### PUT /admin/v1/distribution-lists/{distribution-list-id}

- **Method**: `PUT`
- **Path**: `/admin/v1/distribution-lists/{distribution-list-id}`
- **설명**: DL 정보를 수정합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "emailAddress": "dl_email@domain.com",    "name": "메일링그룹",    "description": "메일그룹 설명",    "startedAt": "2021-09-10T00:00:00+09:00",    "endedAt": "2051-09-10T00:00:00+09:00",    "allowReceiveExternalMailFlag": true,    "externalKey": "",    "organizationId": "",    "distributionItemList": [{        "type": "distributionMember",        "distributionMember": {            "emailAddress": "mail@domain.com",        }    },{        "type": "distributionList",        "distributionList": {            "emailAddress": "mail@domain.com",        }    }],    "displayOrder": 1}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 존재하지 않는 DL
- 500 서버 오류

### DELETE /admin/v1/distribution-lists/{distribution-list-id}

- **Method**: `DELETE`
- **Path**: `/admin/v1/distribution-lists/{distribution-list-id}`
- **설명**: DL 하나를 삭제합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Departments

### POST /admin/v1/departments

- **Method**: `POST`
- **Path**: `/admin/v1/departments`
- **설명**: 부서를 만듭니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "name": "두레이 개발실",                    /* 부서 이름 */    "parentDepartmentId": "1122",               /* 부모 부서 ID */    "nextToDepartmentId": "112233",             /* 화면 순서상 앞 부서 ID, 값이 null 이면 화면 표시 순서상 제일 앞 부서를 만드는 경우 */    "externalKey": "",                          /* externalKey 가 null 이거나 empty 인 경우, 서버에서 생성 */    "emailLocalPart": "",                       /* emailAddress 가 null 이거나 empty 인 경우, 서버에서 생성 */    "useEmailAddress": true,                    /* 해당 부서에서 DL 주소를 생성할지 여부 */    "displayOrder": 1}
```

- displayOrder
    
    - displayOrder 가 들어오는 경우, 그대로 저장합니다.
        
    - displayOrder 와 nextToDepartmentId 가 모두 없는 경우, 제일 앞에 추가합니다.
        
    - nextToDepartmentId 와 displayOrder 가 같이 들어오는 경우, displayOrder 는 무시합니다.

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 200 성공
- 400 입력 오류 - 존재하지 않는 (parent|nextTo)DepartmentId
- 401 권한 없음
- 403 권한 없음
- 409 생성 실패 emailLocalPart, externalKey 등이 겹치는 경우가 이미 존재함
- 500 서버 오류

### GET /admin/v1/departments

- **Method**: `GET`
- **Path**: `/admin/v1/departments`
- **설명**: 부서 목록을 응답합니다.

#### Request

- Parameters
    

```
    page={}                 /* 기본값 0 */
    size={}                 /* 기본값 20 */
    order={}                /* createdAt(기본값), displayOrder */
                            /* order=displayOrder 인 경우 parentDepartmentId 는 필수입니다.
                               displayOrder 는 동일 부모 내에서만 의미가 있는 정렬값이므로
                               부모 부서가 지정되어야 합니다. 누락 시 400 BAD_REQUEST 가 반환됩니다. */
    type=organization       /* organization 에 mapping 되는 최상위 부서만 응답  */
    parentDepartmentId={}   /* 부모 부서 ID. order=displayOrder 일 때 필수. */
    externalKeys={},{}      /* 부서에 설정된 externalKey로 필터링된 결과 조회시 사용 */
```

- Body
    
    - 없음

#### Response

- Body
    

```
{  "header": {    "isSuccessful": true,    "resultCode": 0,    "resultMessage": ""  },  "result": [    {      "id": 123123,      "externalKey": "ne11515",      "name": "두레이 개발실",      "memberCount": 31,      "emailAddress": "dl_dooray@nhnent.com",      "primaryFlag": true, // true 인 경우, 해당 조직(organization)의 최상위 부서(department). 조직도에서 삭제할 수 없음.      "organization": {        "id": "1222",      }    }  ],  "totalCount": 1}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### GET /admin/v1/departments/{department-id}

- **Method**: `GET`
- **Path**: `/admin/v1/departments/{department-id}`
- **설명**: 부서 하나의 정보를 응답합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{  "header": {    "isSuccessful": true,    "resultCode": 0,    "resultMessage": ""  },  "result": {    "id": "123123",    "externalKey": "ne11515",    "name": "두레이 개발실",    "memberCount": 31,    "emailAddress": "dl_dooray@nhnent.com",    "primaryFlag": true, // true 인 경우, 해당 조직(organization)의 최상위 부서(department). 조직도에서 삭제할 수 없음.    "organization": {      "id": "1222",    }  }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 부서 없음
- 500 서버 오류

### PUT /admin/v1/departments/{department-id}

- **Method**: `PUT`
- **Path**: `/admin/v1/departments/{department-id}`
- **설명**: 부서 하나의 정보를 수정합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "name": "두레이 개발실",                /* null 이면 수정 안함 */    "externalKey": "ne111112222200000",     /* null 이면 수정 안함 */    "emailLocalPart": "",                   /* emailLocalPart 값이 null or "" 이면 삭제. 아니면 무조건 update */    "useEmailAddress": true,    "displayOrder": 1}
```

- displayOrder
    
    - displayOrder 가 들어오는 경우, 그대로 저장합니다.
        
    - displayOrder 가 없는 경우, displayOrder 를 변경하지 않습니다.

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 부서 없음
- 409 수정 실패 - externalKey, emailLocalPart 등이 겹침
- 500 서버 오류

### DELETE /admin/v1/departments/{department-id}

- **Method**: `DELETE`
- **Path**: `/admin/v1/departments/{department-id}`
- **설명**: 부서를 삭제합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/departments/{department-id}/move

- **Method**: `POST`
- **Path**: `/admin/v1/departments/{department-id}/move`
- **설명**: 조직도 트리 상에서 부서의 위치를 변경합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "parentDepartmentId": "1122",    "nextToDepartmentId": "112233"}
```

- nextToDepartmentId
    
    - null 이면 같은 depth 내에서 가장 첫번째로 위치함
        
    - 112233 이면 같은 depth 내의 112233 department-id 다음에 위치함

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 입력 오류 - 존재하지 않는 (parent|nextTo)DepartmentId
- 401 권한 없음
- 403 권한 없음
- 404 해당 부서 없음
- 500 서버 오류

## Departments > Members

### POST /admin/v1/departments/{department-id}/members

- **Method**: `POST`
- **Path**: `/admin/v1/departments/{department-id}/members`
- **설명**: 특정 부서에 멤버를 추가합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "organizationMemberId": "",    "jobPositionId": "",    "primaryFlag": true, // 여러 부서 중 해당 부서를 기본 부서로 설정함    "leaderFlag": false}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""                    /* department member id */    }}
```

#### HTTP Status

- 200 성공
- 400 입력 오류 - 존재하지 않는 organizationMemberId, jobPositionId
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### GET /admin/v1/departments/{department-id}/members

- **Method**: `GET`
- **Path**: `/admin/v1/departments/{department-id}/members`
- **설명**: 특정 부서에 속한 멤버 목록을 응답합니다.

#### Request

- Parameters
    

```
    page={}             /* 기본값 0 */
    size={}             /* 기본값 20 */
```

- Body
    
    - 없음

#### Response

- Body
    

```
{  "header": {    "isSuccessful": true,    "resultCode": 0,    "resultMessage": ""  },  "result": [    {      "id": "{department-member-id}",      "organizationMember": {        "id": "{member-id}",        "userCode": "",        "idProviderUserId": "",        "name": "",        "externalKey": ""      },      "jobPosition": {        "id": "{job-position-id}",      },      "primaryFlag": true,      "leaderFlag": false    }  ],  "totalCount": 1}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 존재하지 않는 부서
- 500 서버 오류

### GET /admin/v1/departments/{department-id}/members/{department-member-id}

- **Method**: `GET`
- **Path**: `/admin/v1/departments/{department-id}/members/{department-member-id}`
- **설명**: 특정 부서에 속한 멤버 정보를 응답합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": "{department-member-id}",        "organizationMember": {            "id": "{member-id}",            "userCode": "",            "idProviderUserId": "",            "name": "",            "externalKey": ""        },        "jobPosition": {            "id": "{job-position-id}",        },        "primaryFlag": true,        "leaderFlag": false    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 존재하지 않는 부서 또는 존재하지 않는 멤버
- 500 서버 오류

### PUT /admin/v1/departments/{department-id}/members/{department-member-id}

- **Method**: `PUT`
- **Path**: `/admin/v1/departments/{department-id}/members/{department-member-id}`
- **설명**: 특정 부서에 속한 멤버 정보를 수정합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    

```
{    "jobPositionId": "",    "primaryFlag": true,    "leaderFlag": false}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 입력 오류 - 존재하지 않는 jobPositionId
- 401 권한 없음
- 403 권한 없음
- 404 존재하지 않는 부서 또는 존재하지 않는 멤버
- 500 서버 오류

### DELETE /admin/v1/departments/{department-id}/members/{department-member-id}

- **Method**: `DELETE`
- **Path**: `/admin/v1/departments/{department-id}/members/{department-member-id}`
- **설명**: 특정 부서에 속한 멤버를 삭제합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/departments/{department-id}/members/set-display-order

- **Method**: `POST`
- **Path**: `/admin/v1/departments/{department-id}/members/set-display-order`
- **설명**: 해당 API는 반드시 사용하기 전에 두레이와 협의가 필요합니다. 미협의시 API 요청을 해도 정렬이 되지 않습니다. 특정 부서에 속한 멤버 목록의 정렬 순서를 변경합니다. department-id 대신 externalKey로도 요청할 수 있습니다.

#### Request

- Body
    

```
[    {        "organizationMemberId": "",        "displayOrder": 1    },    {        "organizationMemberId": "",        "displayOrder": 2    }]
```

- organizationMemberId, displayOrder 모두 필수 필드입니다.
    
- {department-id}에 해당하는 모든 멤버의 organizationMemberId가 requestBody에 포함되어야 합니다.
    
    - 다르거나 미포함시 400 에러응답

#### Response

- Body
    

```
{  "header": {    "isSuccessful": true,    "resultCode": 0,    "resultMessage": ""  },  "result": null}
```

#### HTTP Status

- 200 성공
- 400 잘못된 request body로 요청
- 401 권한 없음
- 403 권한 없음
- 404 존재하지 않는 부서
- 500 서버 오류

## JobPosition (직책)

### GET /admin/v1/job-positions

- **Method**: `GET`
- **Path**: `/admin/v1/job-positions`
- **설명**: 조직도에서 사용하는 직책 목록을 응답합니다.

#### Request

- Parameters
    

```
    page={}             /* 기본값 0 */
    size={}             /* 기본값 20 */
    externalKey={}      /* externalKey 로 필터링 */
```

- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": 9010,        "name": "사장",        "externalKey": "",        "displayOrder": 1    },{        "id": 9011,        "name": "부사장",        "externalKey": "",        "displayOrder": 2    }],    "totalCount": "21",}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### GET /admin/v1/job-positions/{job-position-id}

- **Method**: `GET`
- **Path**: `/admin/v1/job-positions/{job-position-id}`
- **설명**: 조직도에서 사용하는 직책을 응답합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": 9010,        "name": "사장",        "externalKey": "",        "displayOrder": 1    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/job-positions/organize

- **Method**: `POST`
- **Path**: `/admin/v1/job-positions/organize`
- **설명**: 직책을 전체 재구성합니다. 직책 재구성시 사라지는 직책이 있는 경우 다음과 같이 동작합니다. 사라지는 직책을 가진 분들은 직책이 없는 것으로 변경되고,

#### Request

```
[{    "name": "",    "externalKey": "",    "displayOrder": 1, /* option */}]
```

- displayOrder 값이 모두 비어있을 경우 배열의 순서가, 직책의 정렬 순서입니다.
    
- displayOrder 값을 설정해 직접 직책의 정렬 순서를 설정할 수 있습니다.
    
    - displayOrder 값을 직접 설정할 경우 모두 설정해야 합니다.
        
    - 일부만 설정할 수 없습니다.

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "",        "externalKey": "",        "displayOrder": 1,    }]}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 409 삭제해야하는 직위가 사용중 상태에 있음
- 500 서버 오류

### POST /admin/v1/organizations/{organization-id}/job-positions/organize

- **Method**: `POST`
- **Path**: `/admin/v1/organizations/{organization-id}/job-positions/organize`
- **설명**: `{organization-id}` 별 직책을 재구성합니다. 동작은 /admin/v1/job-positions/organize API와 동일합니다. 동작 설명 예시)

#### Request

```
[{    "name": "",    "externalKey": "",    "displayOrder": 1, /* option */}]
```

- displayOrder 값이 모두 비어있을 경우 배열의 순서가, 직책의 정렬 순서입니다.
    
- displayOrder 값을 설정해 직접 직책의 정렬 순서를 설정할 수 있습니다.
    
    - displayOrder 값을 직접 설정할 경우 모두 설정해야 합니다.
        
    - 일부만 설정할 수 없습니다.

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "",        "externalKey": "",        "displayOrder": 1,    }]}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 409 삭제해야하는 직위가 사용중 상태에 있음
- 500 서버 오류

## JobRank (직위/직급)

### GET /admin/v1/job-ranks

- **Method**: `GET`
- **Path**: `/admin/v1/job-ranks`
- **설명**: 조직도에서 사용하는 직위 목록을 응답합니다.

#### Request

- Parameters
    

```
    page={}             /* 기본값 0 */
    size={}             /* 기본값 20 */
    externalKey={}      /* externalKey 로 필터링 */
```

- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": 9010,        "name": "사장",        "externalKey": "",        "displayOrder": 1    },{        "id": 9011,        "name": "부사장",        "externalKey": "",        "displayOrder": 2    }],    "totalCount": 2,}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### GET /admin/v1/job-ranks/{job-rank-id}

- **Method**: `GET`
- **Path**: `/admin/v1/job-ranks/{job-rank-id}`
- **설명**: 조직도에서 사용하는 직위를 응답합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": 9010,        "name": "사장",        "externalKey": "",        "displayOrder": 1    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/job-ranks/organize

- **Method**: `POST`
- **Path**: `/admin/v1/job-ranks/organize`
- **설명**: 직위를 전체 재구성합니다. 직위 재구성시 사라지는 직위가 있는 경우 다음과 같이 동작합니다. 사라지는 직위를 가진 분들은 직위가 없는 것으로 변경되고,

#### Request

```
[{    "name": "",    "externalKey": "",    "displayOrder": 1, /* option */}]
```

- displayOrder 값이 모두 비어있을 경우 배열의 순서가, 직위의 정렬 순서입니다.
    
- displayOrder 값을 설정해 직접 직위의 정렬 순서를 설정할 수 있습니다.
    
    - displayOrder 값을 직접 설정할 경우 모두 설정해야 합니다.
        
    - 일부만 설정할 수 없습니다.

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "",        "displayOrder": 1,        "externalKey": ""    }]}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 409 삭제해야하는 직책이 사용중 상태에 있음
- 500 서버 오류

### POST /admin/v1/organizations/{organization-id}/job-ranks/organize

- **Method**: `POST`
- **Path**: `/admin/v1/organizations/{organization-id}/job-ranks/organize`
- **설명**: `{organization-id}` 별 직위을 재구성합니다. 동작은 /admin/v1/job-ranks/organize API와 동일합니다. 동작 설명 예시)

#### Request

```
[{    "name": "",    "externalKey": "",    "displayOrder": 1, /* option */}]
```

- displayOrder 값이 모두 비어있을 경우 배열의 순서가, 직위의 정렬 순서입니다.
    
- displayOrder 값을 설정해 직접 직위의 정렬 순서를 설정할 수 있습니다.
    
    - displayOrder 값을 직접 설정할 경우 모두 설정해야 합니다.
        
    - 일부만 설정할 수 없습니다.

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "",        "externalKey": "",        "displayOrder": 1,    }]}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 409 삭제해야하는 직위가 사용중 상태에 있음
- 500 서버 오류

## Metering > Members

### GET /admin/v1/metering/members/{member-id}/limit-setting

- **Method**: `GET`
- **Path**: `/admin/v1/metering/members/{member-id}/limit-setting`
- **설명**: 특정 사용자의 쿼터 정보를 확인합니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "string"    },    "result": {        "limitBytes": 10023802244    }}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### PUT /admin/v1/metering/members/{member-id}/limit-setting

- **Method**: `PUT`
- **Path**: `/admin/v1/metering/members/{member-id}/limit-setting`
- **설명**: 특정 사용자의 쿼터 정보를 변경합니다.

#### Request

- Body
    

```
{    "limitBytes": 10023802244}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Meetings

### POST /admin/v2/meetings

- **Method**: `POST`
- **Path**: `/admin/v2/meetings`
- **설명**: 화상회의를 개설합니다.

#### Request

```
{    "subject": "화상회의 제목",                     /* (필수) */    "callbackUrl": "https://callback.sample.re.kr", /* 결과 전송 콜백 URL */    "host": {        "emailAddress": "local-part@domain-part",   /* (필수) 회의 개설자 이메일  */        "externalKey": "string",                       /* 개설자를 구분하기 위한 id*/        "name": "개설자",                           /* (필수) 회의 개설자 이름 - 화면 표시용 */        "timezoneName": "Asia/Seoul",               /* timezoneName default utc */        "locale": "ko-KR"                           /* locale (ko-KR, ja-JP, en-US(default)) */    },    "externalKey": "string",                  /* 화상회의를 구별하기 위한 id */    "config": {        "password": "123123"                            /* 화상회의 비밀번호 */    }}
```

- `(필수)` 라고 입력된 필드는 반드시 입력해 주셔야 하는 필드입니다.
    
- 화상회의 비밀번호
    
    - ""(빈문자열) 입력시 6자리 문자열을 무작위로 생성하여 응답합니다.
        
    - 비밀번호 입력시 6자리 문자열이 아닌 경우 에러 응답합니다.
        
    - 민간환경
        
        - null 입력 혹은 필드가 없을 경우, 비밀번호 없이 화상회의가 개설됩니다.
            
    - 공공환경
        
        - (필수) 필드가 없거나, 값이 null인 경우 에러 응답합니다.
            
- callback url
    
    - 화상대화 종료시, 종료 정보를 callbak url 로 전달합니다.
        
    - https 443 포트만 허용합니다.

#### Response

```
{    "header":{        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "success"    },    "result": {        "id": "3ad1b370-04a1-11ec-9317-c515aabd2e8b",                                          /* 화상회의 id */        "url": "https://meeting.gov-dooray.com/meeting/3ad1b370-04a1-11ec-9317-c515aabd2e8b",  /* 화상회의 입장 url */        "password": "123456"                                                                   /* 화상회의 입장 비밀번호 */    }}
```

#### Callback

- 화상 대화가 끝난 경우, 생성할 때 보낸 callback url 로 종료를 알립니다.
    
- POST 로 전달합니다.
    
- Content-Type 은 `application/json` 입니다.
    
- callback 의 request body 로 아래 내용을 전달합니다.
    

```
{    "roomId": "3b5a8e70-0c8b-11eb-8e03-afa0dcd72a49", /* 화상회의 id */    "subject": "화상회의 제목",    "callbackUrl": "https://callback.sample.re.kr",    "host": {        "name": "개설자",        "emailAddress": "local-part@domain-part",        "externalId": "string",        "timezoneName": "Asia/Seoul"    },    "startTime": "2020-12-07T10:00:00+09:00",      /* 화상회의 개설시 받은 예정 시작시각 ISO 8601 */    "endTime": "2020-12-07T11:00:00+09:00",        /* 화상회의 개설시 받은 예정 정료시각 ISO 8601 */    "confStartTime": "2020-12-07T10:00:00+09:00",  /* 화상회의가 실제 개설된 시각 ISO 8601 */    "confEndTime": "2020-12-07T11:00:00+09:00",    /* 화상회의가 실제 종료된 시각 ISO 8601 */    "externalMeetingId": "",                       /* 화상회의 개설시 받은 화상회의 구분 문자열 */    "attendees": [                                 /* 화상회의 참석한 사용자 목록 */        { "name" : "참석자1",          "emailAddress" : "local-part@domain-part",          "externalId": "",          "totalSec" : 900,          "firstEnterTime": "2020-12-07T10:00:00+09:00",            "lastExitTime": "2020-12-07T10:15:00+09:00",           }    ],}
```

- callback의 응답으로 아래와 같이 보내주셔야 합니다.
    
    - Result 가 SUCCESS 가 아닐 경우 콜백 URL 호출을 3회까지 재시도합니다.
        

```
{	"result": "SUCCESS", /* enum - SUCCESS | FAIL | ERROR */}
```

#### 화상회의 url에 parameter를 주어 입장하는 방법

접속 URL 예시

- [https://meeting.gov-dooray.com/meeting/f60f6490-0c6b-11eb-ac8e-390b72a6bb58?email=hgjang@nhn.com&id=hgjang@nhn.com&integrationname=sample&name=hgjang](https://meeting.gov-dooray.com/meeting/f60f6490-0c6b-11eb-ac8e-390b72a6bb58?email=hgjang@nhn.com&id=hgjang@nhn.com&integrationname=sample&name=hgjang)
    

host로 접속하는 방법 - host.emailAddress 로 입력한 email parameter를 입력하여 접속합니다.

- [https://meeting.gov-dooray.com/meeting/f60f6490-0c6b-11eb-ac8e-390b72a6bb58?email=hgjang@nhn.com](https://meeting.gov-dooray.com/meeting/f60f6490-0c6b-11eb-ac8e-390b72a6bb58?email=hgjang@nhn.com)
    
- email - 참여자 email주소
    
- id - 참여자 아이디
    
- name - 참여자 이름
    
- integrationname - 연동이름 (보통 연동하는 쪽의 멤버를 구분하는 문자열)

#### HTTP Status

- 원문에 별도 명시 없음

### GET /admin/v2/meetings/{meeting-id}

- **Method**: `GET`
- **Path**: `/admin/v2/meetings/{meeting-id}`
- **설명**: 화상회의 상태를 조회합니다.

#### Request

- 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "success"    },     "result": {        "content": {            "status" : "end"  // enum - notExist | process | end         }    }}
```

- notExist - {meeting-id}에 해당하는 화상회의 방이 존재하지 않습니다.
    
- process - {meeting-id}에 해당하는 화상회의가 진행중입니다.
    
- end - {meeting-id}에 해당하는 화상회의가 종료되었습니다.

#### HTTP Status

- 원문에 별도 명시 없음

## MailRelayRules

### POST /admin/v1/mail-relay-rules

- **Method**: `POST`
- **Path**: `/admin/v1/mail-relay-rules`
- **설명**: 메일 포워딩시에 적용할 mail-relay-rule 정의합니다.

#### Request

- Body
    

```
{    "name": "",    "relaySmtps": ["server-domain or ip 1"]   /* 순서대로 첫 번째 부터발송 시도 */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 200 성공
- 400 요청 메시지 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### GET /admin/v1/mail-relay-rules

- **Method**: `GET`
- **Path**: `/admin/v1/mail-relay-rules`
- **설명**: 메일 포워딩시에 적용할 mail-relay-rule 을 확인합니다.

#### Request

- 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "",    },    "result": [{        "id": "",                               /* mail-relay-rule-id */        "name": "other-domain.com 으로 릴레이",        "relaySmtps": ["relay1.other-domain.com", "relay2.other-domain.com"]    }],    "totalCount": 1}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### GET /admin/v1/mail-relay-rules/{mail-relay-rule-id}

- **Method**: `GET`
- **Path**: `/admin/v1/mail-relay-rules/{mail-relay-rule-id}`
- **설명**: 메일 포워딩시에 적용할 mail-relay-rule 을 확인합니다.

#### Request

- 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "",    },    "result": {        "id": "",                               /* mail-relay-rule-id */        "name": "other-domain.com 으로 릴레이",        "relaySmtps": ["relay1.other-domain.com", "relay2.other-domain.com"]    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### PUT /admin/v1/mail-relay-rules/{mail-relay-rule-id}

- **Method**: `PUT`
- **Path**: `/admin/v1/mail-relay-rules/{mail-relay-rule-id}`
- **설명**: 메일 포워딩시에 적용할 mail-relay-rule 을 변경합니다.

#### Request

- Body
    

```
{    "name": "other-domain.com 으로 릴레이",    "relaySmtps": ["relay1.other-domain.com", "relay2.other-domain.com"]}
```

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "",    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 요청 메시지 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### DELETE /admin/v1/mail-relay-rules/{mail-relay-rule-id}

- **Method**: `DELETE`
- **Path**: `/admin/v1/mail-relay-rules/{mail-relay-rule-id}`
- **설명**: 메일 포워딩시에 적용할 mail-relay-rule 을 삭제합니다.

#### Request

- 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "",    },    "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Services > Mail

### GET /admin/v1/services/mail/members/{member-id}/mails

- **Method**: `GET`
- **Path**: `/admin/v1/services/mail/members/{member-id}/mails`
- **설명**: 사용자 특정 메일함의 최근 메일 최대 20개의 간략 정보를 응답합니다. 포틀릿 등에서 사용할 수 있는 용도로 제공합니다.

#### Request

- Parameters
    

```
    size=10           /* 최대 20, 기본 10 */
    folderName=inbox  /* inbox, sent */
    read={}           /* true false */
```

- `read`
    
    - 값이 true 이면, 읽은 메일만 응답합니다.
        
    - 값이 false 이면, 읽지 않은 메일만 응답합니다.
        
    - 값이 주어지지 않으면, 읽음 상태에 관계없이 응답합니다.
        
- `folderName`
    
    - 조회할 메일함을 선택합니다.
        
    - 기본 값 : inbox
        
    - 가능한 값
        
        - inbox : 받은 메일함
            
        - sent : 보낸 메일함

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "1",        "serviceUrl": "https://{some-url}",        "users": {            "from": {                               /* 메일 발신인 */                "type": "emailUser",                "emailUser": {                    "name": "sender",                    "emailAddress": "sender@dooray.com"                }            },            "to": [{                                /* 메일 수신인 */                "type": "emailUser",                "emailUser": {                    "name": "receiver",                    "emailAddress": "receiver@dooray.com"                }            }]        },        "createdAt": "2020-05-12T09:24:51+09:00",   /* 메일 생성 시간, 일반적으로 메일함에 수신된 시간 */        "subject": "메일 제목",                      /* 메일 제목 */        "annotations": {            "favorited": true                       /* 중요 메일 표시, 별표 */        },        "mailSummary": {            "priority": 1,                          /* 중요 표시 1(high), 3(normal), 5(low) */            "flags": {                "read": true,                       /* 읽음 처리 여부 */                "calendar": false,                  /* 일정 메일 여부 */            },            "sentAt": "2020-05-12T09:24:51+09:00",  /* 메일 보낸 시각 */            "mimeSize": 1234,                       /* 메일 마임 크기 bytes */            "fileCount": 1                          /* 첨부파일 개수 */        }    }]}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/services/mail/members/{member-id}/mails/retrieve

- **Method**: `POST`
- **Path**: `/admin/v1/services/mail/members/{member-id}/mails/retrieve`
- **설명**: 메일 회수 합니다. 특정 사용자의 메일함에서 요청 body 의 내용과 일치하는 메일을 회수합니다. 회수가능한 메일의 조건은 다음과 같습니다. (다음 중 하나를 만족하면 회수됩니다.)

#### Request

- Body
    

```
{    "mimeMessageId": "",    /* 메일 원문에 포함된 Message-ID 헤더의 값 */    "headerFrom": "",       /* 메일 본문에 표현되는 보낸 사람 주소 From  */    "subject": ""           /* 메일 제목 */}
```

- `mimeMessageId`
    
    - 메일 원문에 포함된 Message-Id 헤더의 값
        
    - 보통 `Message-ID` 헤더로 표현
        
- `headerFrom`
    
    - 메일 본문에 표현되는 보낸 사람 주소
        
    - 보통 `From` 헤더로 표현
        
- `subject`
    
    - 메일 제목

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": "",        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Services > Contacts

### POST /admin/v1/services/contacts/members/{member-id}/contacts

- **Method**: `POST`
- **Path**: `/admin/v1/services/contacts/members/{member-id}/contacts`
- **설명**: 사용자 계정의 주소록에 데이타를 추가 추가합니다.

#### Request

- Body
    

```
{    "name": "",                         /* 이름 */    "firstName": "",                    /* 이름 */    "lastName": "",                     /* 성 */    "middleName": "",    "prefixName": "",    "suffixName": "",    "nickname": "",                     /* 별명 */    "jobTitle": "",                     /* 직급 */    "company": "",                      /* 회사 */    "department": "",                   /* 부서 */    "note": "",                         /* 메모 */    "favorited": false,    "addresses": [{        "type": "",                     /* custom office home */        "typeName": "",                 /* type 이 custom 인 경우 사용 */        "street": "",        "state": "",        "postcode": "",        "city": "",        "country": ""    }],    "phones": [{        "type": "",                     /* custom mobile office home fax */        "typeName": "",                 /* type 이 custom 인 경우 사용 */        "countryCode": "",        "number": "",        "default": false    }],    "emails": [{        "type": "",                     /* custom office home */        "typeName": "",                 /* type 이 custom 인 경우 사용 */        "emailAddress": "",        "default": false    }],    "urls": [{        "type": "",                     /* custom homepage office blog */        "typeName": "",                 /* type 이 custom 인 경우 사용 */        "value": ""    }],    "socialMedia": [{        "type": "",                     /* custom line facebook instagram twitter */        "typeName": "",                 /* type 이 custom 인 경우 사용 */        "value": ""    }],    "anniversaries": [{        "type": "",                     /* custom birthday anniversary */        "calendarType": "",             /* gregorian, lunar */        "typeName": "",                 /* type 이 custom 인 경우 사용 */        "value": ""    }],    "labelNames": [""]                 /* 추가할 label 이름,                                          존재하지 않는 라벨 이름이 오는 경우 라벨을 생성함.                                          이미 존재하는 라벨 이름이 오는 경우 해당 라벨을 사용.                                        */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": {        "id": ""                        /* 생성된 주소록 contact id */    }}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### GET /admin/v1/services/contacts/members/{member-id}/contacts/{contact-id}

- **Method**: `GET`
- **Path**: `/admin/v1/services/contacts/members/{member-id}/contacts/{contact-id}`
- **설명**: 특정 사용자 주소록 내용 하나를 확인합니다. 참고: 사용자의 주소록 전체 목록을 볼 수 있는 기능은 admin-api 에서 제공하지 않습니다.

#### Request

- 없음

#### Response

```
{    "header": {        "resultCode": 0,        "resultMessage": "OK",        "isSuccessful": true    },    "result": {        "name": "신건영",        "firstName": "",        "lastName": "",        "middleName": "",        "prefixName": "",        "suffixName": "",        "nickname": "",        "jobTitle": "",        "company": "",        "department": "",        "note": "",        "favorited": false,        "addresses": [{            "type": "",                     /* custom office home */            "typeName": "",                 /* type 이 custom 인 경우 사용 */            "street": "",            "state": "",            "postcode": "",            "city": "",            "country": ""        }],        "phones": [{            "type": "",                     /* custom mobile office home fax */            "typeName": "",                 /* type 이 custom 인 경우 사용 */            "countryCode": "",            "number": "",            "default": false        }],        "emails": [{            "type": "",                     /* custom office home */            "typeName": "",                 /* type 이 custom 인 경우 사용 */            "emailAddress": "",            "default": false        }],        "urls": [{            "type": "",                     /* custom homepage office blog */            "typeName": "",                 /* type 이 custom 인 경우 사용 */            "value": ""        }],        "socialMedia": [{            "type": "",                     /* custom line facebook instagram twitter */            "typeName": "",                 /* type 이 custom 인 경우 사용 */            "value": ""        }],        "anniversaries": [{            "type": "",                     /* custom birthday anniversary */            "calendarType": "",             /* gregorian, lunar */            "typeName": "",                 /* type 이 custom 인 경우 사용 */            "value": ""        }],        "labels": [{            "id": ""        }, {            "id": ""        }]    }}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 404 해당 정보 없음
- 500 서버 오류

### PUT /admin/v1/services/contacts/members/{member-id}/contacts/{contact-id}

- **Method**: `PUT`
- **Path**: `/admin/v1/services/contacts/members/{member-id}/contacts/{contact-id}`
- **설명**: 사용자 주소록 내용 하나를 수정합니다.

#### Request

- Body
    

```
{    "name": "",                         /* 이름 */    "firstName": "",                    /* 이름 */    "lastName": "",                     /* 성 */    "middleName": "",    "prefixName": "",    "suffixName": "",    "nickname": "",                     /* 별명 */    "jobTitle": "",                     /* 직급 */    "company": "",                      /* 회사 */    "department": "",                   /* 부서 */    "note": "",                         /* 메모 */    "favorited": false,    "addresses": [{        "type": "",                     /* custom office home */        "typeName": "",                 /* type 이 custom 인 경우 사용 */        "street": "",        "state": "",        "postcode": "",        "city": "",        "country": ""    }],    "phones": [{        "type": "",                     /* custom mobile office home fax */        "typeName": "",                 /* type 이 custom 인 경우 사용 */        "countryCode": "",        "number": "",        "default": false    }],    "emails": [{        "type": "",                     /* custom office home */        "typeName": "",                 /* type 이 custom 인 경우 사용 */        "emailAddress": "",        "default": false    }],    "urls": [{        "type": "",                     /* custom homepage office blog */        "typeName": "",                 /* type 이 custom 인 경우 사용 */        "value": ""    }],    "socialMedia": [{        "type": "",                     /* custom line facebook instagram twitter */        "typeName": "",                 /* type 이 custom 인 경우 사용 */        "value": ""    }],    "anniversaries": [{        "type": "",                     /* custom birthday anniversary */        "calendarType": "",             /* gregorian, lunar */        "typeName": "",                 /* type 이 custom 인 경우 사용 */        "value": ""    }],    "labelNames": [""]                 /* 추가할 label 이름,                                          존재하지 않는 라벨 이름이 오는 경우 라벨을 생성함.                                          이미 존재하는 라벨 이름이 오는 경우 해당 라벨을 사용.                                        */}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 정보 없음
- 500 서버 오류

### DELETE /admin/v1/services/contacts/members/{member-id}/contacts/{contact-id}

- **Method**: `DELETE`
- **Path**: `/admin/v1/services/contacts/members/{member-id}/contacts/{contact-id}`
- **설명**: 사용자 주소록 내용 하나를 삭제합니다.

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Services > Project

### GET /admin/v1/services/project/projects/*/tasks

- **Method**: `GET`
- **Path**: `/admin/v1/services/project/projects/*/tasks`
- **설명**: 기존 사용자의 담당/참조 업무 목록을 조회합니다. 건수는 최근 7건으로 고정입니다.

#### Request

- Parameters
    
    - toMemberId, ccMemberId 둘 중 하나는 필수입니다.
        
    - toMemberId, ccMemberId 둘 다 있으면 toMemberId 로 동작합니다.
        

```
    toMemberId        /* 담당 업무 조회할 대상 멤버 ID */
    ccMemberId        /* 참조 업무 조회할 대상 멤버 ID */
```

#### Response

- Body
    

```
{  "header": {    "resultCode": 0,    "resultMessage": "",    "isSuccessful": true  },  "result": [    {      "id": "1", // 업무 ID      "number": 2, // 프로젝트 내 업무 번호      "project": {        "id": "3", // 프로젝트 ID        "code": "project-code" // 프로젝트 코드      },      "users": {        "from": { // 등록자 정보          "type": "member",          "member": {            "organizationMemberId": "4"          }        }      },      "subject": "업무 제목", // 업무 제목      "workflowClass": "registered", // 업무 상태      "serviceUrl": "https://{tenant-domain}/project/tasks/{post-id}" // 해당 업무 페이지로 바로가는 URL    }  ],  "totalCount": 94 // 총 담당/참조 업무 개수}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## Services > Task

### POST /admin/v1/services/task/members/{member-id}/drafts

- **Method**: `POST`
- **Path**: `/admin/v1/services/task/members/{member-id}/drafts`
- **설명**: 개별 사용자 업무 임시보관함에 업무를 생성합니다. 생성된 업무의 ID 와 URL 을 응답합니다. 사용자 브라우저에서 업무를 이어서 쓸 수 있는 쓰기창 URL 이 제공됩니다.

#### Request

- Body
    

```
{    "users": {        "to": [ /* 업무 담당자 목록 */            {                "type": "member",            /* "member" | "emailUser" */                "member": {                    "organizationMemberId": "4001486894085833278"                }            },            {                "type": "emailUser",                "emailUser": {                    "emailAddress": "alencion@alencion.com",                    "name": "이름"                }            }        ],        "cc": [ /* 업무 참조자 목록 */            {                "type": "member",                "member": {                    "organizationMemberId": "4073967801511419460"                }            }        ]    },    "subject": "제목을 입력합니다.",    "body": {        "mimeType": "text/html",            /* "text/html" "text/x-markdown" */        "content": "본문을 입력합니다."    },    "dueDate": "2019-10-08T18:00:00+09:00", /* ISO8601, 마감일 */    "priority": "high"                       /* highest, high, normal, low, lowest, none */}
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultMessage": "",        "resultCode": 0    },    "result": {        "id": "1",                          /* draft-id */        "url": "/task/write/draft/1"    }}
```

#### HTTP Status

- 200 - 성공
- 400
- 403
- 500

### POST /admin/v1/services/task/members/{member-id}/drafts/{draft-id}/files

- **Method**: `POST`
- **Path**: `/admin/v1/services/task/members/{member-id}/drafts/{draft-id}/files`
- **설명**: 기존에 생성되어 있는 task-draft 에 파일을 첨부합니다.

#### Request

- multipart/form-data
    

```
curl --location 'https://{api-domain}/admin/v1/services/task/members/{member-id}/drafts/{draft-id}/files' \
--header 'Authorization: dooray-api {API_KEY}' \
--form 'file=@"/path/to/file.png"'
```

#### Response

```
{    "header": {        "isSuccessful": true,        "resultMessage": "",        "resultCode": 0    },    "result": null}
```

#### HTTP Status

- 200 - 성공
- 400
- 403
- 500

## Services > Calendar

### GET /admin/v1/services/calendar/members/{member-id}/calendars/*/events

- **Method**: `GET`
- **Path**: `/admin/v1/services/calendar/members/{member-id}/calendars/*/events`
- **설명**: 사용자의 이벤트 목록을 조회합니다.

#### Request

- Parameters
    

|name|description|required|type|available values|default|
|---|---|---|---|---|---|
|timeMin|이 시간 이후(inclusive)의 이벤트를 응답|true|string|ISO 8601 `<date>T<time><timezone>`<br><br>yyyy-MM-ddThh:mm:ss+hh:mm|-|
|timeMax|이 시간 미만(exclusive)의 이벤트를 응답|true|string|ISO 8601 `<date>T<time><timezone>`<br><br>yyyy-MM-ddThh:mm:ss+hh:mm|-|

- Parameters 제약 조건
    
    - 조회 기간의 끝이 시작보다 앞이면(timeMax < timeMin) 400 에러 응답
        
    - 조회 기간이 51일 이상이면(timeMax >= timeMin + 51days) 400 에러 응답
        
    - 조건에 맞는 일정 수가 300개를 초과하면 에러 응답

#### Response

- Body
    

```
{  "header": {    "resultCode": 0,    "resultMessage": "",    "isSuccessful": true  },  "result": [    {      "id": "1",      "calendar": {        "id": "2",        "color": "#1335ac"      },      "startedAt": "2022-08-30T11:00:00+09:00",      "endedAt": "2022-08-30T11:30:00+09:00",      "wholeDayFlag": false,      "subject": "테스트",      "category": "general",      "serviceUrl": "{some-url}", // 해당 일정 페이지로 바로가는 URL    }    // ,...  ],  "totalCount": 1}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/services/calendar/fetch-busy-hours

- **Method**: `POST`
- **Path**: `/admin/v1/services/calendar/fetch-busy-hours`
- **설명**: 멤버의 일정을 확인하는 API

#### Request

- Body
    

```
{
    /* 사용자 요청 순서대로 응답합니다. */
    "organizationMemberIds": ["{organizaitonMemberId}", "{organizationMemberId}"], 
    "beginDateTime": "",             /* 확인할 일정 범위의 시작 시간입니다. 예) 2024-01-01T00:00:00+09:00 */
    "endDateTime": ""                /* 확인할 일정 범위의 마지막 시간입니다. 예) 2024-01-02T00:00:00+09:00 */
}
```

- 제한 사항
    
    - 시간 범위의 제한 - 7일
        
    - 사용자 수의 제한 - 20명
        
- 사용예제
    

```
# 두레이 사용자 ID(organizationMemberId) "123", "456" 두 명의 2024년 1월 1일 하루의 일정을 조회 
{
    "organizationMemberIds": ["123","456"],
    "beginDateTime": "2024-01-01T00:00:00+09:00",
    "endDateTime": "2024-01-02T00:00:00+09:00"
}
```

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "member": {                             /* 멤버 정보 */            "id": "{organizationMemberId}",             "name": "",            "primaryDepartment": {              /* 사용자 소속 부서 */                "id": "",                "name": ""            },            "defaultOrganization": {            /* 사용자 소속 조직 (회사) */                "id": "",                 "name": ""            },            "positionName": ""                  /* 사용자 직책 */        },        "busyHours": [{                         /* 멤버의 점유된 시간 목록 */            "startedAt": "2024-01-01T10:40:00+09:00",            "endedAt": "2024-01-01T11:00:00+09:00"        }],        "officeHours": [{                       /* 멤버의 근무 시간 */            "begin": "2024-01-01T09:00:00+09:00",            "end": "2024-01-01T18:00:00+09:00"        }]    }]}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 400 요청 오류
- 사용자 수의 제한 초과
- 시간 범위의 제한 초과
- 500 서버 오류

## Services > Reservation

### GET /admin/v1/services/reservation/reservable-resources

- **Method**: `GET`
- **Path**: `/admin/v1/services/reservation/reservable-resources`
- **설명**: 특정 멤버를 기준으로 예약 가능한 자원을 조회하는 API 입니다. {member-id}는 GET /admin/v1/members API 등을 활용해서 조회하실 수 있습니다.

#### Request

- Parameters
    

```
resourceCategoryType=meetingRoom           /* (필수) meetingRoom */
timeMin=2025-01-01T09:00:00+09:00          /* (필수) 시작 시간  ISO8601 포맷 */
timeMax=2025-01-01T10:00:00+09:00          /* (필수) 끝 시간 ISO8601 포맷 */
fromOrganizationMemberId={member-id}       /* (필수) member-id에 해당하는 멤버 기준으로 사용할 수 있는 자원 조회 */
```

- resourceCategoryType - 현재 meetingRoom 만 지원
    
- timeMin - 현재 시간 보다 빠르게 설정할 수 없음
    
- timeMax - timeMin(시작 시간) 보다 빠르게 설정할 수 없음
    
- fromOrganizationMemberId - 예약 조회를 하고자 하는 기준이 되는 멤버id

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [{        "id": "3",        "name": "회의실 4-0",        "description": "A동에 4층에 있는 회의실",        "detail": {            "resourceCategoryType": "meetingRoom",            "meetingRoom": {                "meetingRoomType": "meetingRoom",                         "capacity": 10,                           /* 수용 인원 */                "presentationAvailable": false,           /* PT 가능 여부 */                "mobilePresentationAvailable": false,     /* 모바일 PT 가능 여부 */                "conferencingAvailable": false             /* 화상회의 가능 여부 */            }        }    }]}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 API 토큰 오류
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/services/reservation/resource-reservations

- **Method**: `POST`
- **Path**: `/admin/v1/services/reservation/resource-reservations`
- **설명**: 자원을 예약 합니다.

#### Request

- Body
    

```
{    "resourceId": "3",                            /* (필수) 예약할 자원의 id */    "startedAt": "2025-06-16T15:30:00+09:00",     /* (필수) 시작 시간 */    "endedAt": "2025-06-16T16:30:00+09:00",       /* (필수) 종료 시간 */    "subject": "두레이 활성화 논의 미팅",               /* (필수) 내용 (예약 내용, 일정 제목) */    "body": {                                     /* 설명 */        "mimeType": "text/x-markdown",            /* 현재 text/x-markdown만 지원 */        "content": "두레이 활성화 방안에 대해 논의 합니다."    },    "users": {                                            "from": {                                 /* (필수) 예약 등록자 */            "type": "member",             "member": {                "organizationMemberId": "1"            }        },         "to": [{                                  /* 필수 참석자 (Attendee) */            "type": "member",                     /* 멤버 (Member Type) */            "member": {                "organizationMemberId": "2"       /* 멤버 ID (Organization Member Id) */            }        }],        "cc": [{                                  /* 선택 참석자 (Optional Attendees) */            "type": "member",            "member": {                "organizationMemberId": "2"            }        }]    },    "createCalenderEvent": false                  /* 캘린더에 일정 등록 여부 true:등록, false:미등록*/}
```

- resourceId - GET /admin/v1/services/reservation/reservable-resources API 등으로 조회할 수 있습니다.
    
    - $.result[].id 에 해당하는 값

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 API 토큰 오류
- 403 권한 없음
- 500 서버 오류

### DELETE /admin/v1/services/reservation/resource-reservations/{resource-reservation-id}?fromOrganizationMemberId={member-id}

- **Method**: `DELETE`
- **Path**: `/admin/v1/services/reservation/resource-reservations/{resource-reservation-id}?fromOrganizationMemberId={member-id}`
- **설명**: 예약을 취소합니다. fromOrganizationMemberId 파라미터 {member-id}에 해당하는 멤버의 예약만 삭제할 수 있습니다.

#### Request

- Parameters
    

```
fromOrganizationMemberId={memberId} /* (필수) 자원 예약자 memberId */
```

- fromOrganizationMemberId - 자원예약 예약자의 memberId

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 API 토큰 오류
- 403 권한 없음
- 500 서버 오류

## Services > Board

### GET /admin/v1/services/board/members/{member-id}/articles/recent

- **Method**: `GET`
- **Path**: `/admin/v1/services/board/members/{member-id}/articles/recent`
- **설명**: {member-id}에 해당하는 멤버가 접근가능한 최근 게시글 조회

#### Request

query parameter

- board_id: 최근 게시글을 조회할 게시판 아이디.
    
    - default: null (접근 가능한 전체 게시판 대상으로 게시글 조회)
        
- createdWithIn
    
    - default: 7d (7일 이내 생성)
        
    - available value: 1d ~ 7d
        
    - e.g.) createdWithIn=7d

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
            "id": "4213357785744766818",                // 게시글 id
            "subject": "test",                          // 제목
            "createdAt": "2025-12-01T16:49:50+09:00",   // 생성일
            "board": {                                  // 게시판 
                "id": "3216797330209828764",            // 게시판 id
                "name": "자유게시판"                       // 게시판 이름
            },
            "heading": {                                // 말머리 
                "id": "3718458726769981583",            // 말머리 id
                "name": "공지"                           // 말머리 내용
            },
            "creator": {                                // 게시글 생성자
                "id": "3216797315776651092",            // member id
                "name": ""                              // 이름
            },
            "commentCount": 0,                          // 댓글 개수
            "noticeFlag": false,                        // 공지 여부
            "serviceUrl": "https://{dooray 도메인}/home/3216797330209828764/4213357785744766818" // 게시글 url
        }
    ],
    "totalCount": 1
}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 500 서버 오류

### GET /admin/v1/services/board/members/{member-id}/organizations/{organization-id}/boards/{board-id}/articles

- **Method**: `GET`
- **Path**: `/admin/v1/services/board/members/{member-id}/organizations/{organization-id}/boards/{board-id}/articles`
- **설명**: 특정 게시판에서 사용자가 읽을 수 있는 게시글 목록을 조회합니다.

#### Request

- Parameters
    

|name|description|required|type|available values|default|
|---|---|---|---|---|---|
|page|페이지 번호|false|number|0 ~ n-1|0|
|size|페이지당 item 개수|false|number|1 ~ 20|5|

#### Response

- Body
    

```
{  "header": {    "isSuccessful": true,    "resultCode": 0,    "resultMessage": ""  },  "result": [    {      "id": "1",      "board": {        "id": "2"      },      "heading": {        "id": "3",        "name": "말머리"      },      "favoriteFlag": false,      "subject": "게시글 제목",      "commentCount": 0,      "fileFlag": false,      "creator": {        "id": "4",        "name": "작성자"      },      "readFlag": false,      "createdAt": "2022-07-20T14:20:45+09:00",      "noticeFlag": false,      "noticeStartAt": null,      "noticeEndAt": null,      "serviceUrl": "{some-url}" // 해당 게시글 페이지 URL    }    // ,...  ],  "totalCount": 1}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### POST /admin/v1/services/boards/{board-id}/articles/generate-article-id

- **Method**: `POST`
- **Path**: `/admin/v1/services/boards/{board-id}/articles/generate-article-id`
- **설명**: 해당 API는 migration 용도로 제공됩니다. 게시글 id를 생성 합니다. `{board-id}`에 해당하는 게시판에 게시글을 작성합니다.

#### Request

- Body
    
    - 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "Success"    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 원문에 별도 명시 없음

### POST /admin/v1/services/boards/{board-id}/articles/{article-id}/migrate-article

- **Method**: `POST`
- **Path**: `/admin/v1/services/boards/{board-id}/articles/{article-id}/migrate-article`
- **설명**: 해당 API는 migration 용도로 제공됩니다. `{board-id}`에 해당하는 게시판에 게시글을 작성합니다. `{board-id}` 확인 방법

#### Request

**Headers**

- X-DLP-Inspection - required/skip(default)
    
    - skip - DLP 검사 미수행
        
    - required - DLP 검사 수행
        
    - 테넌트예 DLP 설정이 되어있는 경우 사용
        

**Request body**

```
{    "subject": "", // 제목    "heading": { // 말머리        "value": "(optional)"    },    "creator": { // 작성자        "emailAddress": "(optional)",        "name": "(optional)"    },    "body": {        "mimeType": "text/html", // (필수) text/html 혹은 text/x-markdown        "content": ""    },    "createdAt": "2020-12-31T08:59:58+09:00" // 작성일 ISO-8601 format}
```

- heading.value 등록시 게시판의 말머리가 설정됩니다.
    
    - heading.value에 입력한 말머리가 게시판에 등록되어 있지 않은 경우, 게시판 등록에 실패합니다.
        
    - heading.value 값이 null 인 경우 말머리 없이 게시글을 등록합니다.
        
    - e.g. 해당 게시판(board)에 말머리 `공지` 가 있다면, heading.value 필드에 "공지"를 입력하셔서 말머리 등록할 수 있습니다.
        
- emailAddress 등록시 두레이에 emailAddress에 해당하는 멤버가 있는 경우 해당 멤버로 등록됩니다.
    
    - 해당하는 멤버가 두명 이상인 경우에는 단순 문자열로 등록됩니다.

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "Success"    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 원문에 별도 명시 없음

### POST /admin/v1/services/boards/{board-id}/articles/{article-id}/migrate-file

- **Method**: `POST`
- **Path**: `/admin/v1/services/boards/{board-id}/articles/{article-id}/migrate-file`
- **설명**: 해당 API는 migration 용도로 제공됩니다. `{article-id}`에 해당하는 게시글에 첨부파일을 업로드합니다. 파일은 게시글에 설정된 제한설정에 의해 업로드 되지 않을 수 있습니다.

#### Request

**Parameters**

```
type={inline_image | general}
```

- inline_image 타입으로 추가시 게시글 첨부파일 목록에 보이지 않습니다.
    
- general 타입으로 추가시 게시글 첨부파일 목록에 보입니다.
    

**Headers**

- X-DLP-Inspection - required/skip(default)
    
    - skip - DLP 검사 미수행
        
    - required - DLP 검사 수행
        
    - 테넌트예 DLP 설정이 되어있는 경우 사용
        

**Request body**

- Content-Type: `multipart/form-data` 형태로 file과 json 데이터를 보내주셔야 합니다.
    
    - file=파일 정보
        
    - body=json 정보
        

```
{    "creator": {        "emailAddress": "(optional)",        "name": "(optional)"    },    "createdAt": "2020-12-31T08:59:58+09:00" // 작성일 ISO-8601 format}
```

#### Response

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": {        "id": "3606853437382421505", // file-id        "name": "name",        "mimeType": "image/png",        "type": "inline_image",        "size": "0",        "createdAt": "2023-08-17T21:13:55.784887+09:00",        "extension": "png"    }}
```

#### Example

- curl
    

```
curl --request POST 'https://admin-api.dooray.com/admin/v1/services/boards/{board_id}/articles/{article_id}/migrate-file' \
--header 'Content-Type: multipart/form-data' \
--header 'Authorization: dooray-api {token}' \
--form 'file=@"/.../test.md"' \
--form 'body="{\"creator\": {\"emailAddress\": \"gildong@dooray.com\", \"name\":\"gildong\"}, \"createdAt\": \"2020-12-31T08:59:58+09:00\"}"'
```

#### HTTP Status

- 원문에 별도 명시 없음

### POST /admin/v1/services/boards/{board-id}/articles/{article-id}/comments/generate-comment-id

- **Method**: `POST`
- **Path**: `/admin/v1/services/boards/{board-id}/articles/{article-id}/comments/generate-comment-id`
- **설명**: 해당 API는 migration 용도로 제공됩니다. `{article-id}`에 해당하는 게시글에 댓글을 추가합니다. `{article-id}`는 `POST /admin/v1/services/boards/{boardId}/articles/generate-article-id` API로 생성하여 사용합니다.

#### Request

- Body
    
    - 없음

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "Success"    },    "result": {        "id": ""    }}
```

#### HTTP Status

- 원문에 별도 명시 없음

### POST /admin/v1/services/boards/{board-id}/articles/{article-id}/comments/{comment-id}/migrate-comment

- **Method**: `POST`
- **Path**: `/admin/v1/services/boards/{board-id}/articles/{article-id}/comments/{comment-id}/migrate-comment`
- **설명**: 해당 API는 migration 용도로 제공됩니다. `{article-id}`에 해당하는 게시글에 댓글을 추가합니다. 파일은 게시글에 설정된 제한설정에 의해 업로드 되지 않을 수 있습니다.

#### Request

**Headers**

- X-DLP-Inspection - required/skip(default)
    
    - skip - DLP 검사 미수행
        
    - required - DLP 검사 수행
        
    - 테넌트예 DLP 설정이 되어있는 경우 사용
        

**Request body**

```
{   "creator": {      "emailAddress": "(optional)",      "name": "(optional)"   },   "body": {      "mimeType": "text/html", // (필수) text/html 혹은 text/x-markdown      "content": "" // 댓글 본문   },   "createdAt": "2020-12-31T08:59:58+09:00" // 작성일 ISO-8601 format}
```

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": "Success"    },    "result": {        "commentId": "",        "articleId": ""    }}
```

#### HTTP Status

- 원문에 별도 명시 없음

### POST /admin/v1/services/boards/{board-id}/articles/{article-id}/comments/{comment-id}/migrate-file

- **Method**: `POST`
- **Path**: `/admin/v1/services/boards/{board-id}/articles/{article-id}/comments/{comment-id}/migrate-file`
- **설명**: 해당 API는 migration 용도로 제공됩니다. `{comment-id}`에 해당하는 댓글에 첨부파일을 업로드 합니다.

#### Request

**Parameters**

```
type={inline_image | general}
```

- inline_image 타입으로 추가시 게시글 첨부파일 목록에 보이지 않습니다.
    
- general 타입으로 추가시 게시글 첨부파일 목록에 보입니다.
    

**Headers**

- X-DLP-Inspection - required/skip(default)
    
    - skip - DLP 검사 미수행
        
    - required - DLP 검사 수행
        
    - 테넌트예 DLP 설정이 되어있는 경우 사용
        

**Request body**

- Content-Type: `multipart/form-data` 형태로 file과 json 데이터를 보내주셔야 합니다.
    
    - file=파일 정보
        
    - body=json 정보
        

```
{    "creator": {        "emailAddress": "(optional)",        "name": "(optional)"    },    "createdAt": "2020-12-31T08:59:58+09:00" // 작성일 ISO-8601 format}
```

#### Response

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": {        "id": "3606856628728948343", // file-id        "name": "name",        "mimeType": "application/pdf",         "type": "general",        "size": "0",        "createdAt": "2023-08-17T21:20:16.222771+09:00",        "extension": "pdf"    }}
```

#### Example

- curl
    

```
curl --request POST 'https://admin-api.dooray.com/admin/v1/services/boards/{board_id}/articles/{article_id}/comments/{comment-id}/migrate-file' \
--header 'Content-Type: multipart/form-data' \
--header 'Authorization: dooray-api {token}' \
--form 'file=@"/.../첨부파일.md"' \
--form 'body="{\"creator\": {\"emailAddress\": \"gildong@dooray.com\", \"name\":\"gildong\"}, \"createdAt\": \"2020-12-31T08:59:58+09:00\"}"'
```

#### HTTP Status

- 원문에 별도 명시 없음

## Settings

### GET /admin/v1/settings/mail.smtp-tls-forced-domains

- **Method**: `GET`
- **Path**: `/admin/v1/settings/mail.smtp-tls-forced-domains`
- **설명**: 꼭 TLS 로만 메일을 발송해야하는 도메인 목록을 확인합니다.

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    },    "result": {        "smtpTlsForcedDomains": [{            "domain": "federalreserve.gov",            "name": "미국연방준비은행"        }, {            "domain": "bankofengland.co.uk",            "name": "영국중앙은행"        }]    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### PUT /admin/v1/settings/mail.smtp-tls-forced-domains

- **Method**: `PUT`
- **Path**: `/admin/v1/settings/mail.smtp-tls-forced-domains`
- **설명**: TLS로만 메일을 발송해야하는 도메인 목록을 덮어씁니다. 주의0 TLS 로만 메일 발송이 가능한 도메인을 지정하려면, 우선 두레이로 연락하여 해당 기능을 켜야 합니다.

#### Request

- Body
    

```
{    "smtpTlsForcedDomains": [{        "domain": "federalreserve.gov",        "name": "미국연방준비은행"    }, {        "domain": "bankofengland.co.uk",        "name": "영국중앙은행"    }]}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "",        "isSuccessful": true    }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## EmploymentType

### POST /admin/v1/employment-types

- **Method**: `POST`
- **Path**: `/admin/v1/employment-types`
- **설명**: 고용형태를 생성합니다.

#### Request

- Body
    

```
{  "name": ""}
```

- name - 필수값

#### Response

- Body
    

```
{  "header": {    "isSuccessful": true,    "resultCode": "",    "resultMessage": ""  },  "result": {    "id": ""  }}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### GET /admin/v1/employment-types

- **Method**: `GET`
- **Path**: `/admin/v1/employment-types`
- **설명**: 고용형태 리스트를 조회합니다.

#### Request

- 없음

#### Response

- Body
    

```
{  "header": {    "isSuccessful": true,    "resultCode": "",    "resultMessage": ""  },  "result": [{    "id": "",    "name": "정규직"  }]}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

### PUT /admin/v1/employment-types/{employment-type-id}

- **Method**: `PUT`
- **Path**: `/admin/v1/employment-types/{employment-type-id}`
- **설명**: 고용형태를 수정합니다.

#### Request

- Body
    

```
{  "name": ""}
```

#### Response

- Body
    

```
{  "header": {    "isSuccessful": true,    "resultCode": "",    "resultMessage": ""  },  "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 고용형태 없음
- 500 서버 오류

### DELETE /admin/v1/employment-types/{employment-type-id}

- **Method**: `DELETE`
- **Path**: `/admin/v1/employment-types/{employment-type-id}`
- **설명**: 고용형태를 삭제합니다.

#### Request

- 없음

#### Response

- Body
    

```
{  "header": {    "isSuccessful": true,    "resultCode": "",    "resultMessage": ""  },  "result": null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 403 권한 없음
- 404 해당 고용형태 없음
- 500 서버 오류

## mfa-disabled-members

### GET /admin/v1/mfa-disabled-members

- **Method**: `GET`
- **Path**: `/admin/v1/mfa-disabled-members`
- **설명**: 로그인 2차 인증 제외된 멤버 목록을 조회 합니다.

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultMessage": "success",        "resultCode": 0    },    "result": [        {            "organizationMemberId": "3941380018962216775"        }    ]}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 500 서버 오류

### POST /admin/v1/mfa-disabled-members

- **Method**: `POST`
- **Path**: `/admin/v1/mfa-disabled-members`
- **설명**: 한 멤버를 로그인 2차 인증 제외 처리합니다.

#### Request

- Body
    

```
{    "organizationMemberId": "3941380018962216775"}
```

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "success",        "isSuccessful": true    },    result: null}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 500 서버 오류

### DELETE /admin/v1/mfa-disabled-members/{member-id}

- **Method**: `DELETE`
- **Path**: `/admin/v1/mfa-disabled-members/{member-id}`
- **설명**: `{member-id}` 멤버의 2차 인증 제외 설정을 제거합니다. `{member-id}`와 `{organizationMemberId}` 는 같은 필드입니다. e.g.) /admin/v1/mfa-disabled-members/3941380018962216775

#### Request

- 없음

#### Response

- Body
    

```
{    "header": {        "resultCode": 0,        "resultMessage": "success",        "isSuccessful": true    },    result: null}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 500 서버 오류

## Workplace (근무지)

### GET /admin/v1/workplaces

- **Method**: `GET`
- **Path**: `/admin/v1/workplaces`
- **설명**: 테넌트에 설정된 모든 근무지 목록을 가져옵니다.

#### Request

- Parameters
    
    - 없음
        
- Body
    
    - 없음

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": [      {        "id": "4129190786645674363", // 근무지 ID        "externalKey": "custom-key01", // 근무지 externalKey        "name": "근무지 1", // 근무지 이름        "address": "성남시 분당구 222", // 근무지 주소        "postalCode": "12345", // 근무지 우편번호        "displayOrder": 1, // 정렬 순서        "visibility": true, // 멤버에게 근무지 공개 여부        "organizationIds": [          "4062620772025423971",          "4062072620729078664"        ] // 근무지가 할당된 조직 ID 목록      },      {        "id": "4129190786085238186",        "externalKey": "custom-key02",        "name": "근무지 2",        "address": "서울시 구로구 222",        "postalCode": "12346",        "displayOrder": 2,        "visibility": false,        "organizationIds": []      }    ],    "totalCount": "2",}
```

#### HTTP Status

- 200 성공
- 401 권한 없음
- 500 서버 오류

### POST /admin/v1/workplaces/organize

- **Method**: `POST`
- **Path**: `/admin/v1/workplaces/organize`
- **설명**: 근무지를 전체 재구성합니다. `externalKey` 는 필수입니다. 각 근무지를 식별할 수 있는 식별자입니다. 근무지 재구성시 다음과 같이 동작합니다.

#### Request

```
[  {    "externalKey": "custom-key01", // 근무지 externalKey    "name": "근무지 1", // 근무지 이름    "address": "성남시 분당구 222", // 근무지 주소    "postalCode": "12345", // 근무지 우편번호    "displayOrder": 1, // 정렬 순서    "visibility": true, // 멤버에게 근무지 공개 여부    "organizationIds": [      "4062620772025423971",      "4062072620729078664"    ] // 근무지가 할당된 조직 ID 목록  },  {    "externalKey": "custom-key02",    "name": "근무지 2",    "address": "서울시 구로구 222",    "postalCode": "12346",    "displayOrder": 2,    "visibility": false,    "organizationIds": []  }]
```

- displayOrder 값을 설정해 직접 근무지의 정렬 순서를 설정할 수 있습니다.
    
    - displayOrder 값을 모두 설정해야 합니다. 빈 값은 허용하지 않습니다.
        
    - displayOrder 값이 중복되는 경우, 생성 순서에 따라 정렬됩니다.

#### Response

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 요청 오류
- 401 권한 없음
- 403 권한 없음
- 500 서버 오류

## AI Licenses

### POST /admin/v1/licenses/{license-name}/members/grant

- **Method**: `POST`
- **Path**: `/admin/v1/licenses/{license-name}/members/grant`
- **설명**: 지정된 라이센스를 여러 멤버에게 부여합니다. 라이센스 보유 좌석 수를 초과하여 부여할 수 없습니다. **부분 성공이 가능합니다.**

#### Request

- Path Variables
    
    - `license-name` - 부여할 라이센스 종류 (`aiLite` | `aiStandard` | `aiPremium`)
        
- Body
    
    - 라이센스를 부여할 멤버의 `organizationMemberId` 목록
        

```
[    "3941380018962216775",    "3941380018962216776"]
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultMessage": null,        "resultCode": 0    },    "result": [        {            "member": {                "organizationMemberId": "4220431294455348936", // 두레이 사용자 ID                "name": "bori_welcome2",                       // 멤버 이름                "userCode": "bori_welcome2"                    // 멤버 userCode            },            "isSuccessful": true,                              // 해당 멤버에 대한 처리 성공 여부            "errorInfo": null                                  // 실패 시 오류 정보, 성공 시 null        },        {            "member": {                "organizationMemberId": "4220431294455348937",                "name": "bori_welcome3",                "userCode": "bori_welcome3"            },            "isSuccessful": false,            "errorInfo": {                "errorMessage": "라이선스 중복 적용"             // 실패 사유 안내 문구            }        }    ],    "totalCount": 2}
```

#### HTTP Status

- 200 성공 (멤버별 부분 실패가 포함될 수 있음 — `result[].isSuccessful` 확인 필요)
- 400 요청 오류 (잘못된 `license-name` 등)
- 401 권한 없음
- 403 권한 없음
- 404 해당 AI 라이센스 구독 없음
- 500 서버 오류

### POST /admin/v1/licenses/{license-name}/members/revoke

- **Method**: `POST`
- **Path**: `/admin/v1/licenses/{license-name}/members/revoke`
- **설명**: 지정된 라이센스를 여러 멤버에게서 회수합니다.

#### Request

- Path Variables
    
    - `license-name` - 회수할 라이센스 종류 (`aiLite` | `aiStandard` | `aiPremium`)
        
- Body
    
    - 라이센스를 회수할 멤버의 `organizationMemberId` 목록
        

```
[    "3941380018962216775",    "3941380018962216776"]
```

#### Response

- Body
    

```
{    "header": {        "isSuccessful": true,        "resultCode": 0,        "resultMessage": ""    },    "result": null}
```

#### HTTP Status

- 200 성공
- 400 요청 오류 (잘못된 `license-name` 등)
- 401 권한 없음
- 403 권한 없음
- 404 해당 AI 라이센스 구독 없음
- 500 서버 오류
