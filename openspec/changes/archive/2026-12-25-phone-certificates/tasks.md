## 1. iPhone

- [x] 1.1 Read a `.p12`, keep its identity in the keychain for one server, forget it:
  `ClientIdentityTests.testAFileOfOpenSSL3AndAnOlderOne`, `testAWrongPasswordAndAnotherFile`, `testOnlyForItsServerAndForgotten`
- [x] 1.2 Offer it in the check, the web view and downloads, against a server that wants one:
  `ClientIdentityTests.testTheCheckIsRefusedWithoutItAndPassesWithIt`, `testTheWebViewShowsThePageWithIt`
- [x] 1.3 Name the refusal and offer "Choose certificate": `ReadTests.testAServerThatAsksForACertificate`,
  `ClientIdentityTests.testTheAppSaysThatTheServerAsksForOne`, `testARefusalThatIsAPage`

## 2. Android

- [x] 2.1 Offer the certificate chosen in Android's picker in the check, the web view and saved files:
  `StatusCheckTest.refusedWithoutTheCertificateAndLetInWithIt`, `theServerOfACertificate`
- [x] 2.2 Name the refusal and offer "Choose certificate": `StatusCheckTest.asksForACertificate`

## 3. Words

- [x] 3.1 The guide in English and Italian, the installation page, the threat model and the changelog: `make check`
