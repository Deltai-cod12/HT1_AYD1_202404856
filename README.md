# API REST - Hoja de Trabajo 1 (AYD1)

**Estudiante:** Angel Emanuel Rodriguez Corado  
**Carnet:** 202404856

API REST desarrollada en Go para mostrar el nombre del estudiante y su elemento favorito. La version inicial (`v1.0.0`) devuelve la cancion `VIBE - Farruko`. En la rama hotfix se debe reemplazar por el album favorito y actualizar la version de la API a `1.0.1`.

## Ejecutar

Requisito: Go 1.22 o superior.

```bash
go run .
```

La API queda disponible por defecto en el puerto `3000`:

```text
GET http://localhost:3000/api/favorito
```

Prueba desde otra terminal:

```bash
curl http://localhost:3000/api/favorito
```

Si el puerto 3000 ya esta ocupado, puedes iniciar la API en otro puerto. Por ejemplo, en PowerShell:

```powershell
$env:PORT="18080"
go run .
```

Y consultar `http://localhost:18080/api/favorito`.

Respuesta esperada en `v1.0.0`:

```json
{
  "nombre": "Angel Emanuel Rodriguez Corado",
  "favorito": "VIBE - Farruko",
  "tipo": "cancion",
  "version": "1.0.0"
}
```

## Cambio requerido para el hotfix

En `main.go`, al crear `hotfix/reemplazar-cancion-por-album`, sustituir:

- `favorite`: por el nombre exacto del album favorito.
- `favoriteType`: por `album`.
- `apiVersion`: por `1.0.1`.

No se debe hacer este cambio en `main` directamente: debe realizarse en la rama hotfix y luego fusionarse siguiendo la guia `GITFLOW.md`.
