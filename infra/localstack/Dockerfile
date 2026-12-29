# 4.14.0: última versão do LocalStack que sobe sem token de autenticação.
FROM localstack/localstack:4.14.0
# A permissão de execução é definida aqui para não depender do sistema de quem clonou.
COPY --chmod=755 init-aws.sh /etc/localstack/init/ready.d/init-aws.sh
