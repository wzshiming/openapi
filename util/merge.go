package util

import (
	"github.com/wzshiming/openapi/spec"
)

// Merge Added API to root
func Merge(root, added *spec.OpenAPI) {
	if added == nil {
		return
	}

	if root.Paths == nil && len(added.Paths) != 0 {
		root.Paths = spec.Paths{}
	}
	for name, path := range added.Paths {
		rpath, ok := root.Paths[name]
		if !ok {
			root.Paths[name] = path
			continue
		}
		mergePathItem(rpath, path)
	}

	if root.Webhooks == nil && len(added.Webhooks) != 0 {
		root.Webhooks = map[string]*spec.PathItem{}
	}
	for name, path := range added.Webhooks {
		rpath, ok := root.Webhooks[name]
		if !ok {
			root.Webhooks[name] = path
			continue
		}
		mergePathItem(rpath, path)
	}

	root.Tags = append(root.Tags, added.Tags...)

	if added.Components == nil {
		return
	}
	if root.Components == nil {
		root.Components = added.Components
		return
	}
	rcom := root.Components
	com := added.Components
	if rcom.Schemas == nil && len(com.Schemas) != 0 {
		rcom.Schemas = map[string]*spec.Schema{}
	}
	for name, v := range com.Schemas {
		if _, ok := rcom.Schemas[name]; !ok {
			rcom.Schemas[name] = v
		}
	}
	if rcom.Responses == nil && len(com.Responses) != 0 {
		rcom.Responses = map[string]*spec.Response{}
	}
	for name, v := range com.Responses {
		if _, ok := rcom.Responses[name]; !ok {
			rcom.Responses[name] = v
		}
	}
	if rcom.Parameters == nil && len(com.Parameters) != 0 {
		rcom.Parameters = map[string]*spec.Parameter{}
	}
	for name, v := range com.Parameters {
		if _, ok := rcom.Parameters[name]; !ok {
			rcom.Parameters[name] = v
		}
	}
	if rcom.Examples == nil && len(com.Examples) != 0 {
		rcom.Examples = map[string]*spec.Example{}
	}
	for name, v := range com.Examples {
		if _, ok := rcom.Examples[name]; !ok {
			rcom.Examples[name] = v
		}
	}
	if rcom.RequestBodies == nil && len(com.RequestBodies) != 0 {
		rcom.RequestBodies = map[string]*spec.RequestBody{}
	}
	for name, v := range com.RequestBodies {
		if _, ok := rcom.RequestBodies[name]; !ok {
			rcom.RequestBodies[name] = v
		}
	}
	if rcom.Headers == nil && len(com.Headers) != 0 {
		rcom.Headers = map[string]*spec.Header{}
	}
	for name, v := range com.Headers {
		if _, ok := rcom.Headers[name]; !ok {
			rcom.Headers[name] = v
		}
	}
	if rcom.SecuritySchemes == nil && len(com.SecuritySchemes) != 0 {
		rcom.SecuritySchemes = map[string]*spec.SecurityScheme{}
	}
	for name, v := range com.SecuritySchemes {
		if _, ok := rcom.SecuritySchemes[name]; !ok {
			rcom.SecuritySchemes[name] = v
		}
	}
	if rcom.Links == nil && len(com.Links) != 0 {
		rcom.Links = map[string]*spec.Link{}
	}
	for name, v := range com.Links {
		if _, ok := rcom.Links[name]; !ok {
			rcom.Links[name] = v
		}
	}
	if rcom.Callbacks == nil && len(com.Callbacks) != 0 {
		rcom.Callbacks = map[string]*spec.Callback{}
	}
	for name, v := range com.Callbacks {
		if _, ok := rcom.Callbacks[name]; !ok {
			rcom.Callbacks[name] = v
		}
	}
	if rcom.PathItems == nil && len(com.PathItems) != 0 {
		rcom.PathItems = map[string]*spec.PathItem{}
	}
	for name, v := range com.PathItems {
		if _, ok := rcom.PathItems[name]; !ok {
			rcom.PathItems[name] = v
		}
	}
	if rcom.MediaTypes == nil && len(com.MediaTypes) != 0 {
		rcom.MediaTypes = map[string]*spec.MediaType{}
	}
	for name, v := range com.MediaTypes {
		if _, ok := rcom.MediaTypes[name]; !ok {
			rcom.MediaTypes[name] = v
		}
	}
}

// mergePathItem adds the operations of path that rpath does not define yet.
func mergePathItem(rpath, path *spec.PathItem) {
	mergeOperation(&rpath.Get, path.Get)
	mergeOperation(&rpath.Put, path.Put)
	mergeOperation(&rpath.Post, path.Post)
	mergeOperation(&rpath.Delete, path.Delete)
	mergeOperation(&rpath.Options, path.Options)
	mergeOperation(&rpath.Head, path.Head)
	mergeOperation(&rpath.Patch, path.Patch)
	mergeOperation(&rpath.Trace, path.Trace)
	mergeOperation(&rpath.Query, path.Query)
	if rpath.AdditionalOperations == nil && len(path.AdditionalOperations) != 0 {
		rpath.AdditionalOperations = map[string]*spec.Operation{}
	}
	for method, op := range path.AdditionalOperations {
		if _, ok := rpath.AdditionalOperations[method]; !ok {
			rpath.AdditionalOperations[method] = op
		}
	}
}

func mergeOperation(dst **spec.Operation, src *spec.Operation) {
	if src != nil && *dst == nil {
		*dst = src
	}
}
