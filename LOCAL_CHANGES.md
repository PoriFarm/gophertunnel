# 로컬 변경

기준 버전: github.com/sandertv/gophertunnel v1.62.0. 원본 MIT LICENSE를 유지한다.

`minecraft/resource.Pack.WithDownloadURL`을 추가하여 이미 컴파일된 팩에 자체 HTTP 배포 주소를 연결한다. 원본 데이터·UUID·버전·체크섬·암호화 정보는 보존하며 원본 객체를 변경하지 않는다. 외부 URL을 시작 시 다시 다운로드하는 과정 없이 HTTP와 RakNet에 동일 데이터를 제공한다.

버전 업데이트 시 이 변경과 `internal/game/packcdn_protocol_test.go`를 함께 확인한다.

`minecraft.ListenConfig.JoinFailed`를 추가하여 Accept에 나오지 못하고 끝난 접속을 누구였고 왜였는지와 함께 알린다. 로그인이 거절될 때는 Disconnect를 먼저 보내고 게임이 끊을 때까지 기다린다. 로그인 확인용 서명 키(`minecraft/service/jwks.go`)는 서버를 켤 때 미리 받고, 실패하면 다시 받는다. 모르는 키로 서명된 로그인이 오면 많아야 1분에 한 번 다시 받는다(원본 30분). 확인 도구를 얻지 못하면 서버를 켤 때 네 번까지 다시 묻는다. 리스너를 닫을 때 거절된 접속을 6초보다 오래 기다리지 않는다. 버전 업데이트 시 `minecraft/join_failed_test.go`, `minecraft/listener_end_test.go`, `minecraft/service/jwks_test.go`를 함께 확인한다.
