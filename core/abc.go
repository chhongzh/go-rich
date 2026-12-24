package core

import (
	"reflect"

	"github.com/chhongzh/go-rich/geometry"
)

// RichRenderable is the Go counterpart of rich.abc.RichRenderable. In Python
// it is a virtual ABC which any object with __rich_console__ or __rich__
// satisfies; in Go that is the [Renderable] interface (objects which can be
// cast with [RichCastValue] are additionally reported by
// [IsRichRenderable]).
type RichRenderable = Renderable

// RichCast is the Go equivalent of rich.console.RichCast: an object that may
// be "cast" to a console renderable via __rich__.
//
// Implementations return the value to render, which may itself implement
// RichCast to be cast again (see [RichCastValue]).
type RichCast interface {
	Rich() geometry.RenderableType
}

// IsRenderable reports whether an object may be rendered by rich. It mirrors
// rich.protocol.is_renderable: strings, objects implementing Renderable
// (__rich_console__) and objects implementing RichCast (__rich__) are
// renderable.
func IsRenderable(checkObject any) bool {
	switch checkObject.(type) {
	case nil:
		return false
	case string:
		return true
	case Renderable:
		return true
	case RichCast:
		return true
	}
	if checkLegacyRenderable(checkObject) {
		return true
	}
	return false
}

// IsRichRenderable reports whether an object supports the rich render
// protocol, mirroring the subclass hook of rich.abc.RichRenderable. Unlike
// [IsRenderable], plain strings are not considered RichRenderable (matching
// Python, where str has neither __rich__ nor __rich_console__).
func IsRichRenderable(obj any) bool {
	switch obj.(type) {
	case nil:
		return false
	case Renderable:
		return true
	case RichCast:
		return true
	}
	if checkLegacyRenderable(obj) {
		return true
	}
	return false
}

// RichCastValue casts an object to a renderable by repeatedly calling Rich()
// while the value implements [RichCast]. It mirrors rich.protocol.rich_cast,
// including the cycle detection: if casting produces a type that has already
// been visited, the loop stops and the last cast value is returned.
//
// Python also guards against objects which claim to have every attribute (via
// __getattr__) by returning repr(object) when the private _GIBBERISH attribute
// appears to exist. Go has no equivalent of __getattr__, so that check has no
// counterpart here.
func RichCastValue(renderable any) geometry.RenderableType {
	visited := make(map[reflect.Type]bool)
	for {
		caster, ok := renderable.(RichCast)
		if !ok {
			break
		}
		next := caster.Rich()
		if next == nil {
			return nil
		}
		nextType := reflect.TypeOf(next)
		if visited[nextType] {
			// Prevent a potential infinite loop, as in Python.
			return next
		}
		visited[nextType] = true
		renderable = next
	}
	return renderable
}

// CastRenderable is an alias for [RichCastValue], named after the operation
// rather than the Python function rich_cast.
func CastRenderable(renderable any) geometry.RenderableType {
	return RichCastValue(renderable)
}
