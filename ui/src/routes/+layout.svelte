<script lang="ts">
	import favicon from '$lib/assets/favicon.svg';
	import '../app.css';

	let { children } = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="container">
	<aside>
		<a href="/">Home</a>
		<a href="/page1">page1</a>
		<a href="/page2">page2</a>
	</aside>
	<main>
		{@render children?.()}
	</main>
</div>

<style>
	.container {
		display: flex;
		height: 100svh;

		aside {
			width: 100%;
			max-width: 320px;
			display: flex;
			flex-direction: column;
			padding: 1rem;
			gap: 0.5rem;
			background-color: lightblue;

			a {
				padding: 0.5rem 0.25rem;
				display: inline-flex;
				height: fit-content;

				@media (hover: hover) {
					&:hover {
						background-color: royalblue;
					}
				}
			}
		}

		main {
			padding: 1rem;
			flex: 1;
		}
	}
</style>
