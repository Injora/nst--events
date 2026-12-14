import React from 'react';

function createMockIcon(defaultName: string) {
  return function MockIcon(props: any) {
    return React.createElement('Text', props, props?.name || defaultName);
  };
}

export const MaterialIcons = createMockIcon('MaterialIcons');
export const Ionicons = createMockIcon('Ionicons');
export const Feather = createMockIcon('Feather');
export const FontAwesome = createMockIcon('FontAwesome');

export default {
  MaterialIcons,
  Ionicons,
  Feather,
  FontAwesome,
};

