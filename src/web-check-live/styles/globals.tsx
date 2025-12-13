import { Global, css } from '@emotion/react';

const GlobalStyles = () => (
  <Global
    styles={css`
    body {
      margin: 0;
      padding: 0;
      font-family: 'Inter', sans-serif;
    }
    a {
      text-decoration: none;
      color: inherit;
    }
    ul {
      padding: 0;
      margin: 0;
    }
    li {
      list-style: none;
    }
    `}
  />
);

export default GlobalStyles;
