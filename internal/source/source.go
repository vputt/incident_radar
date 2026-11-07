// Package source предоставляет единый способ работы с источниками логов
package source

import (
	"context"
	"io"
)

// Source описывает источник логов, который можно открыть для потокового чтения
type Source interface {
	// Name возвращает имя источника для ошибок и будущего отчета
	Name() string

	// Open открывает источник и передает вызывающему коду право закрыть его
	Open(ctx context.Context) (io.ReadCloser, error)
}
