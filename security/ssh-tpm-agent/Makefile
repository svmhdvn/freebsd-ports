PORTNAME=	ssh-tpm-agent
DISTVERSIONPREFIX=	v
DISTVERSION=	0.9.0
CATEGORIES=	security

MAINTAINER=	siva@FreeBSD.org
COMMENT=	ssh-agent for TPMs
WWW=		https://github.com/Foxboron/ssh-tpm-agent

LICENSE=	MIT
LICENSE_FILE=	${WRKSRC}/LICENSE

USES=		go:modules
GO_MODULE=	github.com/foxboron/ssh-tpm-agent
GO_TARGET=	./cmd/ssh-tpm-add \
		./cmd/ssh-tpm-agent \
		./cmd/ssh-tpm-hostkeys \
		./cmd/ssh-tpm-keygen

PLIST_FILES=	bin/ssh-tpm-add \
		bin/ssh-tpm-agent \
		bin/ssh-tpm-hostkeys \
		bin/ssh-tpm-keygen

.include <bsd.port.mk>
