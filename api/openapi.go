package api

import (
	"reflect"
	"regexp"
	"strings"

	"facette.io/natsort"
	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/go-openapi/spec"
)

func postBuildSwaggerObjectHandler(container *restful.Container) restfulspec.PostBuildSwaggerObjectFunc {
	return func(swo *spec.Swagger) {
		swo.Info = &spec.Info{
			InfoProps: spec.InfoProps{
				Title:       "WebhookService",
				Description: "Webhook as a service",
				Contact: &spec.ContactInfo{
					ContactInfoProps: spec.ContactInfoProps{
						Name:  "x",
						Email: "echo_agi@gmail.com",
						URL:   "http://github.com/x-webhook",
					},
				},
				License: &spec.License{
					LicenseProps: spec.LicenseProps{
						Name: "MIT",
						URL:  "http://mit.org",
					},
				},
				Version: "1.0.0",
			},
		}

		annotateSwaggerTags(container, swo)
	}
}

func enrichModelTypeName(st reflect.Type) (string, bool) {
	var output string
	key := st.String() //v1.APIResponse[github.com.HugoWw/x_apiserver/pkg/resource/v1.AuthData]

	pattern := `\[(.*?)\]`
	re := regexp.MustCompile(pattern)
	match := re.FindStringSubmatch(key)

	if len(match) > 0 {
		// get submatch
		// Example:
		// match[1] = github.com.HugoWw/x_apiserver/pkg/resource/v1.AuthData
		content := match[1]
		end := strings.LastIndex(content, "/")
		replaceContent := content[end+1:]

		output = re.ReplaceAllString(key, "["+replaceContent+"]")
	} else {
		return "", false
	}

	return output, true
}

// annotateSwagger tags does a few things:
//  1. Adds any tags and descriptions created when creating a webservice using one of the helpers
//  2. Loops through all registered webservices and their associated routes and locates any defined tags
//  3. If tag(s) defined, takes first (if more than one) defined and creates a new Swagger Tag definition using the
//     defined tag as the name of the tag and the route's containing webservice's description as the swagger tag
//     description
//  4. Appends tags not defined by webservice helper to the swagger object.
func annotateSwaggerTags(container *restful.Container, swo *spec.Swagger) {
	// used to keep track of tags defined in routes so we don't repeat ourselves.
	routeTags := make(map[string]spec.Tag)

	// loop over all webservices...
	for _, ws := range container.RegisteredWebServices() {
		// localize routes so we aren't shallow copying shit all over the place.
		routes := ws.Routes()
		for i := range routes {
			if v, ok := routes[i].Metadata[restfulspec.KeyOpenAPITags]; ok {
				// for now, only look at the first one
				if tagList, ok := v.([]string); ok && len(tagList) > 0 {
					tagName := tagList[0]
					// check to see if the webservice creator already annotated the tag
					if _, ok = routeTags[tagName]; !ok {
						// check to see if we've already seen a route with this tag.
						if _, ok = routeTags[tagName]; !ok {
							routeTags[tagName] = spec.NewTag(tagName, ws.Documentation(), nil)
						}
					}
				}
			}
		}
	}

	// all this nonsense sorts the tags alphabetically

	tagNames := make([]string, 0)

routeTagOuter:
	for _, tag := range routeTags {
		for _, curr := range tagNames {
			if tag.Name == curr {
				continue routeTagOuter
			}
		}
		tagNames = append(tagNames, tag.Name)
	}

swoTagOuter:
	for _, tag := range swo.Tags {
		for _, curr := range tagNames {
			if tag.Name == curr {
				continue swoTagOuter
			}
		}
		tagNames = append(tagNames, tag.Name)
	}

	var cswo []spec.Tag
	if cl := len(cswo); cl != 0 {
		cswo = make([]spec.Tag, cl)
		copy(cswo, swo.Tags)
	}

	// reset source tags
	swo.Tags = make([]spec.Tag, 0)

	natsort.Sort(tagNames)

finalOuter:
	for _, tagName := range tagNames {
		for _, tag := range routeTags {
			if tag.Name == tagName {
				swo.Tags = append(swo.Tags, tag)
				continue finalOuter
			}
		}
		for _, tag := range cswo {
			if tag.Name == tagName {
				swo.Tags = append(swo.Tags, tag)
			}
		}
	}
}
