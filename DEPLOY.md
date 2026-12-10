# Despliegue en Coolify

## 1. PostgreSQL

Crea un recurso PostgreSQL en Coolify y configura el nombre de la base, el usuario y su contraseña. Conecta las aplicaciones a la misma red interna de Coolify y obtén la cadena de conexión interna, por ejemplo `postgres://usuario:contraseña@postgres-interno:5432/fms?sslmode=disable`. Codifica como URL los caracteres especiales del usuario y la contraseña (por ejemplo, `@` como `%40`). Guarda la cadena real como secreto en Coolify.

## 2. Backend

Crea una aplicación con build pack Dockerfile y directorio base `backend/`. Configura `DATABASE_DSN` con la cadena interna de PostgreSQL. Opcionalmente configura `SERVER_PORT=8091`, `LOG_LEVEL` y `AUTH_COOKIE_SECURE`; `APP_ENV=prod` ya viene en la imagen. Mantén el backend en la red interna, sin dominio ni puerto publicado. Configura el health check HTTP `GET /readyz` en el puerto 8091 (o en el puerto configurado con `SERVER_PORT`). Las migraciones se ejecutan automáticamente al arrancar.

## 3. Frontend

Crea otra aplicación con build pack Dockerfile y directorio base `frontend/`. Configura `BACKEND_URL=http://<nombre-interno-backend>:8091`, usando el nombre interno del servicio backend; no agregues barra final ni ruta. Configura el dominio `https://fms-brisa.saulantonio.com` para el frontend, que escucha en el puerto 80.

## 4. Cloudflare Tunnel

Configura un túnel de Cloudflare para dirigir `fms-brisa.saulantonio.com` al servicio interno del frontend en el puerto 80. Mantén el túnel conectado a la red que permite alcanzar ese servicio y configura el DNS del hostname para el túnel.

## 5. Cloudflare Access

Crea una aplicación self-hosted de Cloudflare Access para `fms-brisa.saulantonio.com` y configura la política de acceso para las personas autorizadas. Comprueba que Access protege el sitio antes de habilitar su uso.

## Variables de las imágenes

| Imagen | Variable | Obligatoria | Ejemplo o valor predeterminado |
| --- | --- | --- | --- |
| Backend | `DATABASE_DSN` | Sí | `postgres://usuario:contraseña@postgres-interno:5432/fms?sslmode=disable` |
| Backend | `SERVER_PORT` | No | `8091` |
| Backend | `LOG_LEVEL` | No | `info` |
| Backend | `AUTH_COOKIE_SECURE` | No | `true` |
| Backend | `APP_ENV` | No; definida en la imagen | `prod` |
| Backend | `ENV` | No; tiene prioridad sobre `APP_ENV` | `prod` |
| Frontend | `BACKEND_URL` | Sí | `http://backend-interno:8091` |

Las variables de configuración del backend también admiten el prefijo `FMS_` (por ejemplo, `FMS_DATABASE_DSN`). Si se define `ENV`, este selecciona el ambiente antes que `APP_ENV`; para esta imagen usa el ambiente de producción.
