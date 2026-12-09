# Tecnologías
Backend - Go
Frontend - React, TypeScript y ViteJS
Data Base - PostgreSQL

# Versiones
Siempre las últimas versiones estables y compatibles entre sí de Go, React, Vite, TypeScript y de todas las dependencias, por seguridad: se están encontrando y parchando vulnerabilidades constantemente.

# Librerías del Frontend
- Datos y utilidades permitidas: TanStack Query, Zustand, Axios, react-hook-form, zod, react-router-dom y recharts.
- No se usa ninguna librería de UI o estilos (Radix, Sonner, clsx, Tailwind, Bootstrap, etc.): ver Styles.

# Comunicación entre Frontend y Backend
El Frontend se debe comunicar mediante proxys hacia el Backend ya que en el despliegue solo el front será expuesto a internet

# Servidor
- El servidor es una Raspberry Pi 5 con 16gb de RAM
- SO nativo de Raspberry(basado en Debian)
- Coolify como plataforma de despliegue y gestión de aplicaciones autoalojada (y todo lo que conlleva como traefik, docker, etc.).
- Cloudflare Tunnels para exponer los servicios a internet
- Cloudflare Access para proteger algunos sitios (en este caso este proyecto ya que no contará con un login complejo)

# Dominio
https://fms-brisa.saulantonio.com

# Auth
- Como tal no existe un auth complejo así que solo debemos ver la forma de cargar los datos del usuario para saber quien está realizando los movimientos, los usuarios Brenda y Saul tendran los mismos permisos, como tal, no habrá nada de Auth más allá de registrar quien hace que movimiento
- El login es un combo-box con los usuarios; el usuario elegido se guarda en una cookie simple y el backend la lee para registrar quién hizo cada movimiento. Sin contraseñas, JWT, refresh tokens ni sesiones.

# Design
Apto para desktop y responsive

# Styles
Unicamente SCSS modules y componentes creados para este proyecto sin más blibliotecas(no tailwind, no bootstrap, etc)

# Architectures
Estos documentos son de otros proyectos: de ellos solo se reutilizan la estructura de carpetas y los patrones (vertical slices, CQRS ligero, repositorios con interfaces, errores tipados, capas del frontend, etc.). Lo específico de esos proyectos (auth JWT, despliegue en un solo contenedor, editor, librerías de UI, versiones) no aplica a FMS; manda este documento.
- Backend: backend/.docs/arquitectura.md
- Frontend: frontend/.docs/ARCHITECTURE.md

# Data Base Design
mcp: dbp
https://dbp.saulantonio.com/proyectos/a1b24b5e-b1b3-4459-bf08-2380ea52f559

# Project Tracking
mcp: pmt
https://pmt.saulantonio.com/projects/ecd92e93-bb29-4d55-b70e-f1a67bbee260
